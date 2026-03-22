package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/google/uuid"

	"code-learning-platform/internal/domain"
)

type CodeRunner struct {
	dockerClient *client.Client
}

func NewCodeRunner() (*CodeRunner, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create docker client: %w", err)
	}

	return &CodeRunner{
		dockerClient: cli,
	}, nil
}

func (r *CodeRunner) RunCode(code string, language domain.Language, tests []domain.TestCase, timeLimit, memoryLimit int) (*domain.SubmissionResult, error) {
	ctx := context.Background()

	// Generate unique container name
	containerName := fmt.Sprintf("code-runner-%s", uuid.New().String()[:8])

	// Prepare code file and test runner based on language
	runnerScript, err := r.prepareRunnerScript(code, language, tests)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare runner script: %w", err)
	}

	// Create container
	resp, err := r.dockerClient.ContainerCreate(
		ctx,
		&container.Config{
			Image:      r.getDockerImage(language),
			Cmd:        []string{"sh", "-c", runnerScript},
			WorkingDir: "/workspace",
			User:       "nobody",
		},
		&container.HostConfig{
			Resources: container.Resources{
				Memory:     int64(memoryLimit) * 1024 * 1024, // Convert MB to bytes
				MemorySwap: int64(memoryLimit) * 1024 * 1024, // No swap
				NanoCPUs:   1000000000,                       // 1 CPU core
			},
			Mounts: []mount.Mount{
				{
					Type:   mount.TypeTmpfs,
					Target: "/tmp",
				},
			},
			ReadonlyRootfs: true,
			AutoRemove:     true,
		},
		nil,
		nil,
		containerName,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create container: %w", err)
	}

	// Set timeout context
	timeout := time.Duration(timeLimit+5) * time.Second
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Start container
	if err := r.dockerClient.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return nil, fmt.Errorf("failed to start container: %w", err)
	}

	// Wait for container to finish
	statusCh, errCh := r.dockerClient.ContainerWait(ctx, resp.ID, container.WaitConditionNotRunning)

	var exitCode int64
	select {
	case err := <-errCh:
		if err != nil {
			return nil, fmt.Errorf("container wait error: %w", err)
		}
	case status := <-statusCh:
		exitCode = status.StatusCode
	case <-ctx.Done():
		// Timeout - kill container
		r.dockerClient.ContainerKill(ctx, resp.ID, "SIGKILL")
		return nil, fmt.Errorf("execution timeout exceeded %d seconds", timeLimit)
	}

	// Get container logs
	logs, err := r.dockerClient.ContainerLogs(ctx, resp.ID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get container logs: %w", err)
	}
	defer logs.Close()

	// Parse output
	var stdout, stderr bytes.Buffer
	_, err = stdcopy.StdCopy(&stdout, &stderr, logs)
	if err != nil {
		return nil, fmt.Errorf("failed to parse container logs: %w", err)
	}

	// Parse test results from stdout
	if exitCode != 0 {
		return &domain.SubmissionResult{
			Success: false,
			Output:  stderr.String(),
			Errors:  []string{fmt.Sprintf("Execution failed with exit code %d", exitCode)},
		}, nil
	}

	return r.parseTestResults(stdout.String())
}

func (r *CodeRunner) prepareRunnerScript(code string, language domain.Language, tests []domain.TestCase) (string, error) {
	testsJSON, err := json.Marshal(tests)
	if err != nil {
		return "", fmt.Errorf("failed to marshal tests: %w", err)
	}

	switch language {
	case domain.Python:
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
    tests = json.loads('''%s''')
    results = []
    
    for i, test in enumerate(tests):
        try:
            start_time = time.time()
            # Execute the solution code
            exec_globals = {}
            exec(open('/workspace/solution.py').read(), exec_globals)
            
            # Get solve function (assume it's named solve)
            if 'solve' in exec_globals:
                result = exec_globals['solve'](test['input'])
            else:
                result = None
                
            execution_time = int((time.time() - start_time) * 1000)
            
            passed = str(result) == test['expected']
            results.append({
                'test_name': f'Test {i+1}',
                'passed': passed,
                'expected': test['expected'],
                'got': str(result),
                'execution_time': execution_time
            })
        except Exception as e:
            results.append({
                'test_name': f'Test {i+1}',
                'passed': False,
                'expected': test['expected'],
                'got': str(e),
                'error': traceback.format_exc()
            })
    
    return results

if __name__ == '__main__':
    results = run_tests()
    print(json.dumps(results))
EOF

python3 /workspace/runner.py
`, code, string(testsJSON)), nil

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
		return fmt.Sprintf(`
cat > /workspace/Solution.java << 'EOF'
public class Solution {
    %s
}
EOF

cat > /workspace/Runner.java << 'EOF'
import java.util.*;
import com.google.gson.Gson;
import java.io.*;

public class Runner {
    public static void main(String[] args) {
        Gson gson = new Gson();
        // Parse tests
        TestCase[] tests = gson.fromJson("%s", TestCase[].class);
        
        List<TestResult> results = new ArrayList<>();
        
        for (int i = 0; i < tests.length; i++) {
            try {
                long startTime = System.currentTimeMillis();
                String result = Solution.solve(tests[i].input);
                long executionTime = System.currentTimeMillis() - startTime;
                
                boolean passed = result.equals(tests[i].expected);
                results.add(new TestResult(
                    "Test " + (i + 1),
                    passed,
                    tests[i].expected,
                    result,
                    executionTime
                ));
            } catch (Exception e) {
                results.add(new TestResult(
                    "Test " + (i + 1),
                    false,
                    tests[i].expected,
                    e.getMessage(),
                    e.toString()
                ));
            }
        }
        
        System.out.println(gson.toJson(results));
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
        String error;
        
        TestResult(String name, boolean passed, String expected, String got, long time) {
            this.test_name = name;
            this.passed = passed;
            this.expected = expected;
            this.got = got;
            this.execution_time = time;
        }
        
        TestResult(String name, boolean passed, String expected, String got, String error) {
            this.test_name = name;
            this.passed = passed;
            this.expected = expected;
            this.got = got;
            this.error = error;
        }
    }
}
EOF

javac -cp ".:/workspace/gson-2.8.9.jar" /workspace/Runner.java
java -cp ".:/workspace" Runner
`, code, string(testsJSON)), nil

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
		return "openjdk:11-jdk-slim"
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
