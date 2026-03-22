package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/google/uuid"

	"code-learning-platform/internal/domain"
	"code-learning-platform/internal/pkg/logger"
)

type CodeRunner struct {
	dockerClient *client.Client
	logger       *logger.Logger // ← добавить поле logger
}

func NewCodeRunner(log *logger.Logger) (*CodeRunner, error) { // ← добавить параметр log
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create docker client: %w", err)
	}

	return &CodeRunner{
		dockerClient: cli,
		logger:       log, // ← инициализировать logger
	}, nil
}

func (r *CodeRunner) RunCode(code string, language domain.Language, tests []domain.TestCase, timeLimit, memoryLimit int) (*domain.SubmissionResult, error) {
	ctx := context.Background()

	r.logger.Infof("=== Running code with language: %s ===", language)
	r.logger.Infof("Number of tests: %d", len(tests))

	// Generate unique container name
	containerName := fmt.Sprintf("code-runner-%s", uuid.New().String()[:8])

	// Prepare code file and test runner based on language
	runnerScript, err := r.prepareRunnerScript(code, language, tests)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare runner script: %w", err)
	}

	// Create container with writable filesystem
	resp, err := r.dockerClient.ContainerCreate(
		ctx,
		&container.Config{
			Image:      r.getDockerImage(language),
			Cmd:        []string{"sh", "-c", runnerScript},
			WorkingDir: "/workspace",
			User:       "root", // Используем root для записи файлов
		},
		&container.HostConfig{
			Resources: container.Resources{
				Memory:     int64(memoryLimit) * 1024 * 1024,
				MemorySwap: int64(memoryLimit) * 1024 * 1024,
				NanoCPUs:   1000000000,
			},
			Mounts: []mount.Mount{
				{
					Type:   mount.TypeTmpfs,
					Target: "/tmp",
					TmpfsOptions: &mount.TmpfsOptions{
						SizeBytes: 100 * 1024 * 1024, // 100MB tmpfs
					},
				},
			},
			ReadonlyRootfs: false, // Разрешаем запись
		},
		nil,
		nil,
		containerName,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create container: %w", err)
	}

	r.logger.Infof("Container created: %s", resp.ID)

	// Set timeout context
	timeout := time.Duration(timeLimit+10) * time.Second
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Start container
	if err := r.dockerClient.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		r.dockerClient.ContainerRemove(ctx, resp.ID, container.RemoveOptions{Force: true})
		return nil, fmt.Errorf("failed to start container: %w", err)
	}

	r.logger.Infof("Container started: %s", resp.ID)

	// Wait for container to finish
	statusCh, errCh := r.dockerClient.ContainerWait(ctx, resp.ID, container.WaitConditionNotRunning)

	var exitCode int64
	select {
	case err := <-errCh:
		if err != nil {
			r.dockerClient.ContainerRemove(ctx, resp.ID, container.RemoveOptions{Force: true})
			return nil, fmt.Errorf("container wait error: %w", err)
		}
	case status := <-statusCh:
		exitCode = status.StatusCode
		r.logger.Infof("Container finished with exit code: %d", exitCode)
	case <-ctx.Done():
		r.logger.Errorf("Execution timeout exceeded %d seconds", timeLimit)
		r.dockerClient.ContainerKill(ctx, resp.ID, "SIGKILL")
		r.dockerClient.ContainerRemove(ctx, resp.ID, container.RemoveOptions{Force: true})
		return nil, fmt.Errorf("execution timeout exceeded %d seconds", timeLimit)
	}

	// Get container logs
	r.logger.Infof("Getting container logs...")
	logs, err := r.dockerClient.ContainerLogs(ctx, resp.ID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
	})
	if err != nil {
		r.logger.Errorf("Failed to get container logs: %v", err)
		r.dockerClient.ContainerRemove(ctx, resp.ID, container.RemoveOptions{Force: true})
		return nil, fmt.Errorf("failed to get container logs: %w", err)
	}
	defer logs.Close()

	// Parse output
	var stdout, stderr bytes.Buffer
	_, err = stdcopy.StdCopy(&stdout, &stderr, logs)
	if err != nil {
		r.logger.Errorf("Failed to parse container logs: %v", err)
		r.dockerClient.ContainerRemove(ctx, resp.ID, container.RemoveOptions{Force: true})
		return nil, fmt.Errorf("failed to parse container logs: %w", err)
	}

	r.logger.Infof("Container stdout: %s", stdout.String())
	if stderr.Len() > 0 {
		r.logger.Infof("Container stderr: %s", stderr.String())
	}

	// Remove container
	if err := r.dockerClient.ContainerRemove(ctx, resp.ID, container.RemoveOptions{Force: true}); err != nil {
		r.logger.Errorf("Failed to remove container: %v", err)
	}

	// Parse test results from stdout
	if exitCode != 0 {
		r.logger.Errorf("Container exited with non-zero code: %d, stderr: %s", exitCode, stderr.String())
		return &domain.SubmissionResult{
			Success: false,
			Output:  stderr.String(),
			Errors:  []string{fmt.Sprintf("Execution failed with exit code %d", exitCode)},
		}, nil
	}

	result, err := r.parseTestResults(stdout.String())
	if err != nil {
		r.logger.Errorf("Failed to parse test results: %v", err)
		return nil, fmt.Errorf("failed to parse test results: %w", err)
	}

	r.logger.Infof("Test results: %d/%d tests passed, score: %d", result.PassedTests, result.TotalTests, result.Score)
	return result, nil
}

func (r *CodeRunner) prepareRunnerScript(code string, language domain.Language, tests []domain.TestCase) (string, error) {
	testsJSON, err := json.Marshal(tests)
	if err != nil {
		return "", fmt.Errorf("failed to marshal tests: %w", err)
	}

	switch language {
	case domain.Python:
		testsJSONBytes, err := json.Marshal(tests)
		if err != nil {
			return "", fmt.Errorf("failed to marshal tests: %w", err)
		}
		testsJSONStr := string(testsJSONBytes)

		return fmt.Sprintf(`
cat > /workspace/solution.py << 'EOF'
%s
EOF

cat > /workspace/runner.py << 'EOF'
import json
import sys
import traceback
import time

def run_tests():
    tests_json = '''%s'''
    
    print("=== DEBUG ===", file=sys.stderr)
    print("Raw tests_json: " + tests_json, file=sys.stderr)
    
    try:
        tests = json.loads(tests_json)
        print("Parsed %%d tests" %% len(tests), file=sys.stderr)
    except Exception as e:
        print("Error parsing JSON: %%s" %% e, file=sys.stderr)
        return [{
            'test_name': 'Parse Error',
            'passed': False,
            'expected': '',
            'got': str(e),
            'error': traceback.format_exc()
        }]
    
    results = []
    
    try:
        exec_globals = {}
        exec(open('/workspace/solution.py').read(), exec_globals)
        print("Solution loaded", file=sys.stderr)
    except Exception as e:
        print("Error loading solution: %%s" %% e, file=sys.stderr)
        return [{
            'test_name': 'Compilation Error',
            'passed': False,
            'expected': '',
            'got': str(e),
            'error': traceback.format_exc()
        }]
    
    if 'solve' not in exec_globals:
        print("Error: 'solve' function not found", file=sys.stderr)
        return [{
            'test_name': 'Missing Function',
            'passed': False,
            'expected': 'solve function',
            'got': 'not found',
            'error': 'The solution must define a function named "solve"'
        }]
    
    for i, test in enumerate(tests):
        try:
            start_time = time.time()
            result = exec_globals['solve'](test['input'])
            execution_time = int((time.time() - start_time) * 1000)
            
            passed = str(result) == str(test['expected'])
            print("Test %%d: %%s -> expected=%%s, got=%%s, passed=%%s" %% (i, test['input'], test['expected'], str(result), passed), file=sys.stderr)
            
            results.append({
                'test_name': 'Test %%d' %% (i + 1),
                'passed': passed,
                'expected': str(test['expected']),
                'got': str(result),
                'execution_time': execution_time
            })
        except Exception as e:
            print("Test %%d error: %%s" %% (i, e), file=sys.stderr)
            results.append({
                'test_name': 'Test %%d' %% (i + 1),
                'passed': False,
                'expected': str(test['expected']),
                'got': str(e),
                'error': traceback.format_exc()
            })
    
    return results

if __name__ == '__main__':
    results = run_tests()
    print(json.dumps(results))
    sys.stderr.write("=== END ===\n")
EOF

python3 /workspace/runner.py
`, code, testsJSONStr), nil

	case domain.JavaScript:
		return fmt.Sprintf(`
cat > /workspace/solution.js << 'EOF'
%s
EOF

cat > /workspace/runner.js << 'EOF'
const fs = require('fs');
const tests = %s;

function runTests() {
    const results = [];
    
    // Load solution
    const solutionCode = fs.readFileSync('/workspace/solution.js', 'utf8');
    eval(solutionCode);
    
    for (let i = 0; i < tests.length; i++) {
        try {
            const startTime = Date.now();
            const result = solve(tests[i].input);
            const executionTime = Date.now() - startTime;
            
            const passed = String(result) === tests[i].expected;
            results.push({
                test_name: 'Test ' + (i + 1),
                passed: passed,
                expected: tests[i].expected,
                got: String(result),
                execution_time: executionTime
            });
        } catch (error) {
            results.push({
                test_name: 'Test ' + (i + 1),
                passed: false,
                expected: tests[i].expected,
                got: error.message,
                error: error.stack
            });
        }
    }
    
    return results;
}

console.log(JSON.stringify(runTests()));
EOF

node /workspace/runner.js
`, code, string(testsJSON)), nil

	case domain.Java:
		testsJSONBytes, err := json.Marshal(tests)
		if err != nil {
			return "", fmt.Errorf("failed to marshal tests: %w", err)
		}
		// Экранируем кавычки для Java строки
		testsJSONStr := strings.ReplaceAll(string(testsJSONBytes), "\"", "\\\"")

		return fmt.Sprintf(`
cat > /workspace/Solution.java << 'EOF'
%s
EOF

cat > /workspace/Runner.java << 'EOF'
import java.util.*;

public class Runner {
    public static void main(String[] args) {
        String testsJson = "%s";
        
        // Simple JSON parser
        List<TestCase> tests = parseJson(testsJson);
        
        List<TestResult> results = new ArrayList<>();
        
        for (int i = 0; i < tests.size(); i++) {
            try {
                long startTime = System.currentTimeMillis();
                String result = Solution.solve(tests.get(i).input);
                long executionTime = System.currentTimeMillis() - startTime;
                
                boolean passed = result.equals(tests.get(i).expected);
                results.add(new TestResult(
                    "Test " + (i + 1),
                    passed,
                    tests.get(i).expected,
                    result,
                    executionTime
                ));
            } catch (Exception e) {
                results.add(new TestResult(
                    "Test " + (i + 1),
                    false,
                    tests.get(i).expected,
                    e.getMessage(),
                    0
                ));
            }
        }
        
        // Output JSON
        System.out.print("[");
        for (int i = 0; i < results.size(); i++) {
            TestResult tr = results.get(i);
            if (i > 0) System.out.print(",");
            System.out.print("{\"test_name\":\"" + tr.test_name + "\",");
            System.out.print("\"passed\":" + tr.passed + ",");
            System.out.print("\"expected\":\"" + tr.expected + "\",");
            System.out.print("\"got\":\"" + tr.got + "\"");
            if (tr.execution_time > 0) {
                System.out.print(",\"execution_time\":" + tr.execution_time);
            }
            System.out.print("}");
        }
        System.out.print("]");
    }
    
    static class TestCase {
        String input;
        String expected;
    }
    
    static class TestResult {
        String test_name;
        boolean passed;
        String expected;
        String got;
        long execution_time;
        
        TestResult(String name, boolean passed, String expected, String got, long time) {
            this.test_name = name;
            this.passed = passed;
            this.expected = expected;
            this.got = got;
            this.execution_time = time;
        }
    }
    
    static List<TestCase> parseJson(String json) {
        List<TestCase> tests = new ArrayList<>();
        // Remove brackets
        json = json.substring(1, json.length() - 1);
        String[] items = json.split("\\},\\{");
        for (String item : items) {
            item = item.replaceAll("[{}\\[\\]\"]", "");
            TestCase test = new TestCase();
            String[] parts = item.split(",");
            for (String part : parts) {
                String[] kv = part.split(":");
                if (kv.length < 2) continue;
                if (kv[0].equals("input")) {
                    test.input = kv[1];
                } else if (kv[0].equals("expected")) {
                    test.expected = kv[1];
                }
            }
            if (test.input != null && test.expected != null) {
                tests.add(test);
            }
        }
        return tests;
    }
}
EOF

javac /workspace/Runner.java
java -cp /workspace Runner
`, code, testsJSONStr), nil

	case domain.Go:
		testsJSONBytes, err := json.Marshal(tests)
		if err != nil {
			return "", fmt.Errorf("failed to marshal tests: %w", err)
		}
		testsJSONStr := string(testsJSONBytes)

		return fmt.Sprintf(`
cat > /workspace/main.go << 'EOF'
package main

import (
    "encoding/json"
    "fmt"
    "os"
    "time"
)

type TestCase struct {
    Input    string `+"`json:\"input\"`"+`
    Expected string `+"`json:\"expected\"`"+`
}

type TestResult struct {
    TestName      string `+"`json:\"test_name\"`"+`
    Passed        bool   `+"`json:\"passed\"`"+`
    Expected      string `+"`json:\"expected\"`"+`
    Got           string `+"`json:\"got\"`"+`
    ExecutionTime int    `+"`json:\"execution_time\"`"+`
}

%s

func main() {
    testsJSON := `+"`"+testsJSONStr+"`"+`
    
    fmt.Fprintf(os.Stderr, "=== DEBUG ===\\n")
    fmt.Fprintf(os.Stderr, "Raw tests_json: %%s\\n", testsJSON)
    
    var tests []TestCase
    if err := json.Unmarshal([]byte(testsJSON), &tests); err != nil {
        fmt.Fprintf(os.Stderr, "Error parsing JSON: %%v\\n", err)
        return
    }
    
    fmt.Fprintf(os.Stderr, "Parsed %%d tests\\n", len(tests))
    
    results := make([]TestResult, 0, len(tests))
    
    for i, test := range tests {
        startTime := time.Now()
        
        result := solve(test.Input)
        executionTime := int(time.Since(startTime).Milliseconds())
        
        passed := result == test.Expected
        
        fmt.Fprintf(os.Stderr, "Test %%d: input=%%s, expected=%%s, got=%%s, passed=%%t\\n", 
            i, test.Input, test.Expected, result, passed)
        
        results = append(results, TestResult{
            TestName:      fmt.Sprintf("Test %%d", i+1),
            Passed:        passed,
            Expected:      test.Expected,
            Got:           result,
            ExecutionTime: executionTime,
        })
    }
    
    output, _ := json.Marshal(results)
    fmt.Println(string(output))
}
EOF

# Компилируем и запускаем с правильными правами
go build -o /workspace/runner /workspace/main.go
chmod +x /workspace/runner
/workspace/runner
`, code), nil

	default:
		return "", fmt.Errorf("unsupported language: %s", language)
	}
}

func (r *CodeRunner) getDockerImage(language domain.Language) string {
	switch language {
	case domain.Python:
		return "python:3.11-alpine"
	case domain.JavaScript:
		return "node:18-alpine"
	case domain.Java:
		return "eclipse-temurin:11-jdk-alpine"
	case domain.Go:
		return "golang:1.21-alpine"
	default:
		return "alpine:latest"
	}
}

func (r *CodeRunner) parseTestResults(output string) (*domain.SubmissionResult, error) {
	var testResults []domain.TestResult
	if err := json.Unmarshal([]byte(output), &testResults); err != nil {
		return nil, fmt.Errorf("failed to parse test results: %w", err)
	}

	totalTests := len(testResults)
	passedTests := 0
	for _, tr := range testResults {
		if tr.Passed {
			passedTests++
		}
	}

	score := 0
	if totalTests > 0 {
		score = (passedTests * 100) / totalTests
	}

	return &domain.SubmissionResult{
		Success:     true,
		TotalTests:  totalTests,
		PassedTests: passedTests,
		Score:       score,
		TestResults: testResults,
	}, nil
}

func (r *CodeRunner) Close() error {
	return r.dockerClient.Close()
}
