# test_simple.ps1 - исправленная версия
$BASE_URL = "http://localhost:8080/api"

Write-Host "=== Simple Test ===" -ForegroundColor Green
Write-Host ""

# 1. Регистрация преподавателя
Write-Host "1. Registering teacher..." -ForegroundColor Yellow
$teacherBody = @{
    email = "teacher_test@test.com"
    password = "password123"
    full_name = "Test Teacher"
    role = "teacher"
} | ConvertTo-Json

try {
    $teacherReg = Invoke-RestMethod -Uri "$BASE_URL/auth/register" -Method Post -Body $teacherBody -ContentType "application/json"
    Write-Host "Teacher registered" -ForegroundColor Green
} catch {
    Write-Host "Teacher may already exist, continuing..." -ForegroundColor Gray
}

# 2. Логин преподавателя
Write-Host "`n2. Login as teacher..." -ForegroundColor Yellow
$loginBody = @{email="teacher_test@test.com"; password="password123"} | ConvertTo-Json
$teacherLogin = Invoke-RestMethod -Uri "$BASE_URL/auth/login" -Method Post -Body $loginBody -ContentType "application/json"
$TEACHER_TOKEN = $teacherLogin.access_token
Write-Host "Teacher logged in" -ForegroundColor Green

# 3. Создание курса
Write-Host "`n3. Creating course..." -ForegroundColor Yellow
$headersTeacher = @{Authorization = "Bearer $TEACHER_TOKEN"}
$courseBody = @{
    title = "Python Programming"
    description = "Learn Python basics"
} | ConvertTo-Json

$course = Invoke-RestMethod -Uri "$BASE_URL/courses" -Method Post -Body $courseBody -ContentType "application/json" -Headers $headersTeacher
$COURSE_ID = $course.id
$COURSE_CODE = $course.code
Write-Host "Course created: $COURSE_ID" -ForegroundColor Green
Write-Host "Course code: $COURSE_CODE" -ForegroundColor Green

# 4. Регистрация студента
Write-Host "`n4. Registering student..." -ForegroundColor Yellow
$studentBody = @{
    email = "student_test@test.com"
    password = "password123"
    full_name = "Test Student"
    role = "student"
} | ConvertTo-Json

try {
    $studentReg = Invoke-RestMethod -Uri "$BASE_URL/auth/register" -Method Post -Body $studentBody -ContentType "application/json"
    Write-Host "Student registered" -ForegroundColor Green
} catch {
    Write-Host "Student may already exist, continuing..." -ForegroundColor Gray
}

# 5. Логин студента (исправлено!)
Write-Host "`n5. Login as student..." -ForegroundColor Yellow
$studentLoginBody = @{email="student_test@test.com"; password="password123"} | ConvertTo-Json  # ← исправлено: используем email студента
$studentLogin = Invoke-RestMethod -Uri "$BASE_URL/auth/login" -Method Post -Body $studentLoginBody -ContentType "application/json"
$STUDENT_TOKEN = $studentLogin.access_token
Write-Host "Student logged in" -ForegroundColor Green

# 6. Присоединение к курсу
Write-Host "`n6. Student joining course..." -ForegroundColor Yellow
$headersStudent = @{Authorization = "Bearer $STUDENT_TOKEN"}
$joinResponse = Invoke-RestMethod -Uri "$BASE_URL/student/courses/$COURSE_CODE/join" -Method Post -Headers $headersStudent
Write-Host "Student joined course" -ForegroundColor Green

# 7. Создание модуля (преподаватель)
Write-Host "`n7. Creating module..." -ForegroundColor Yellow
$moduleBody = @{
    course_id = $COURSE_ID
    title = "Module 1"
    description = "Introduction"
    order_index = 0
} | ConvertTo-Json

$module = Invoke-RestMethod -Uri "$BASE_URL/modules" -Method Post -Body $moduleBody -ContentType "application/json" -Headers $headersTeacher
$MODULE_ID = $module.id
Write-Host "Module created: $MODULE_ID" -ForegroundColor Green

# 8. Создание урока (преподаватель)
Write-Host "`n8. Creating lesson..." -ForegroundColor Yellow
$lessonBody = @{
    module_id = $MODULE_ID
    title = "First Lesson"
    content_text = "Welcome!"
    content_type = "text"
    order_index = 0
} | ConvertTo-Json

$lesson = Invoke-RestMethod -Uri "$BASE_URL/lessons" -Method Post -Body $lessonBody -ContentType "application/json" -Headers $headersTeacher
$LESSON_ID = $lesson.id
Write-Host "Lesson created: $LESSON_ID" -ForegroundColor Green

# 9. Создание задания (преподаватель)
Write-Host "`n9. Creating assignment..." -ForegroundColor Yellow
$testsArray = @(
    @{input = "5"; expected = "10"; weight = 1},
    @{input = "10"; expected = "20"; weight = 1}
)

$assignmentBody = @{
    lesson_id = $LESSON_ID
    title = "Double the Number"
    description = "Write a function that returns double the input"
    language = "python"
    tests_json = $testsArray
    max_score = 100
    time_limit = 5
    memory_limit = 256
} | ConvertTo-Json -Depth 10

$assignment = Invoke-RestMethod -Uri "$BASE_URL/assignments" -Method Post -Body $assignmentBody -ContentType "application/json" -Headers $headersTeacher
$ASSIGNMENT_ID = $assignment.id
Write-Host "Assignment created: $ASSIGNMENT_ID" -ForegroundColor Green

# 10. Запуск тестов (студент)
Write-Host "`n10. Running tests..." -ForegroundColor Yellow
$codeBody = @{
    code = @"
def solve(n):
    return int(n) * 2
"@
} | ConvertTo-Json

try {
    $testResult = Invoke-RestMethod -Uri "$BASE_URL/assignments/$ASSIGNMENT_ID/run-tests" -Method Post -Body $codeBody -ContentType "application/json" -Headers $headersStudent
    Write-Host "Test results:" -ForegroundColor Green
    Write-Host "  Passed: $($testResult.passed_tests)/$($testResult.total_tests)" -ForegroundColor Cyan
    Write-Host "  Score: $($testResult.score)" -ForegroundColor Cyan
} catch {
    Write-Host "Error running tests: $_" -ForegroundColor Red
}

# 11. Отправка решения (студент)
Write-Host "`n11. Submitting solution..." -ForegroundColor Yellow
$submitBody = @{
    code = @"
def solve(n):
    return int(n) * 2
"@
    event_logs = @()
} | ConvertTo-Json

try {
    $submission = Invoke-RestMethod -Uri "$BASE_URL/assignments/$ASSIGNMENT_ID/submit" -Method Post -Body $submitBody -ContentType "application/json" -Headers $headersStudent
    $SUBMISSION_ID = $submission.id
    Write-Host "Submission created: $SUBMISSION_ID" -ForegroundColor Green
} catch {
    Write-Host "Error submitting solution: $_" -ForegroundColor Red
    $SUBMISSION_ID = $null
}

# 12. Ждем и проверяем статус
if ($SUBMISSION_ID) {
    Write-Host "`n12. Waiting for evaluation..." -ForegroundColor Yellow
    Start-Sleep -Seconds 5

    try {
        $status = Invoke-RestMethod -Uri "$BASE_URL/submissions/$SUBMISSION_ID" -Method Get -Headers $headersStudent
        Write-Host "Submission status:" -ForegroundColor Green
        Write-Host "  Status: $($status.status)" -ForegroundColor Cyan
        Write-Host "  Score: $($status.score)" -ForegroundColor Cyan
        if ($status.result_json) {
            Write-Host "  Result: $($status.result_json)" -ForegroundColor Gray
        }
    } catch {
        Write-Host "Error getting status: $_" -ForegroundColor Red
    }
}

Write-Host "`n=== Test Complete ===" -ForegroundColor Green