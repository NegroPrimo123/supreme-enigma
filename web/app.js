// API Configuration
const API_BASE_URL = 'http://localhost:8080/api';

// Global state
let currentUser = null;
let currentToken = null;
let currentCourseId = null;
let codeEditor = null;

// Language modes for CodeMirror
const languageModes = {
    python: 'python',
    javascript: 'javascript',
    java: 'text/x-java',
    go: 'go'
};

// ============ AUTHENTICATION ============
function showLoginForm() {
    document.getElementById('loginForm').style.display = 'block';
    document.getElementById('registerForm').style.display = 'none';
    document.getElementById('authForms').style.display = 'flex';
    document.getElementById('dashboard').style.display = 'none';
}

function showRegisterForm() {
    document.getElementById('loginForm').style.display = 'none';
    document.getElementById('registerForm').style.display = 'block';
    document.getElementById('authForms').style.display = 'flex';
    document.getElementById('dashboard').style.display = 'none';
}

async function login(event) {
    event.preventDefault();
    
    const email = document.getElementById('loginEmail').value;
    const password = document.getElementById('loginPassword').value;
    
    try {
        const response = await fetch(`${API_BASE_URL}/auth/login`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ email, password })
        });
        
        if (!response.ok) throw new Error('Login failed');
        
        const data = await response.json();
        currentUser = data.user;
        currentToken = data.access_token;
        
        localStorage.setItem('token', currentToken);
        localStorage.setItem('user', JSON.stringify(currentUser));
        
        showDashboard();
    } catch (error) {
        alert('Ошибка входа: ' + error.message);
    }
}

async function register(event) {
    event.preventDefault();
    
    const email = document.getElementById('regEmail').value;
    const password = document.getElementById('regPassword').value;
    const full_name = document.getElementById('regFullName').value;
    const role = document.getElementById('regRole').value;
    
    try {
        const response = await fetch(`${API_BASE_URL}/auth/register`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ email, password, full_name, role })
        });
        
        if (!response.ok) throw new Error('Registration failed');
        
        const data = await response.json();
        currentUser = data.user;
        currentToken = data.access_token;
        
        localStorage.setItem('token', currentToken);
        localStorage.setItem('user', JSON.stringify(currentUser));
        
        showDashboard();
    } catch (error) {
        alert('Ошибка регистрации: ' + error.message);
    }
}

function logout() {
    currentUser = null;
    currentToken = null;
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    
    document.getElementById('authButtons').style.display = 'flex';
    document.getElementById('userInfo').style.display = 'none';
    document.getElementById('authForms').style.display = 'flex';
    document.getElementById('dashboard').style.display = 'none';
    
    showLoginForm();
}

function showDashboard() {
    document.getElementById('authForms').style.display = 'none';
    document.getElementById('dashboard').style.display = 'block';
    document.getElementById('authButtons').style.display = 'none';
    document.getElementById('userInfo').style.display = 'flex';
    
    document.getElementById('userName').textContent = currentUser.full_name;
    const roleSpan = document.getElementById('userRole');
    roleSpan.textContent = currentUser.role === 'teacher' ? '👨‍🏫 Преподаватель' : '🎓 Студент';
    roleSpan.setAttribute('data-role', currentUser.role);
    
    if (currentUser.role === 'teacher') {
        document.getElementById('teacherDashboard').style.display = 'block';
        document.getElementById('studentDashboard').style.display = 'none';
        loadTeacherCourses();
    } else {
        document.getElementById('teacherDashboard').style.display = 'none';
        document.getElementById('studentDashboard').style.display = 'block';
        loadStudentCourses();
    }
}

// ============ TEACHER FUNCTIONS ============
async function loadTeacherCourses() {
    try {
        const response = await fetch(`${API_BASE_URL}/courses/my`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to load courses');
        
        const courses = await response.json();
        displayTeacherCourses(courses);
    } catch (error) {
        console.error('Error loading courses:', error);
        document.getElementById('teacherCourses').innerHTML = '<div class="loading">Ошибка загрузки курсов</div>';
    }
}

function displayTeacherCourses(courses) {
    const container = document.getElementById('teacherCourses');
    
    if (courses.length === 0) {
        container.innerHTML = '<div class="loading">📭 У вас пока нет курсов. Создайте первый!</div>';
        return;
    }
    
    container.innerHTML = courses.map(course => `
        <div class="course-card">
            <h3>${escapeHtml(course.title)}</h3>
            <p>${escapeHtml(course.description || 'Нет описания')}</p>
            <div class="course-code">🔑 Код: ${course.code}</div>
            <div class="course-meta">
                <span>📅 ${new Date(course.created_at).toLocaleDateString()}</span>
                <button class="btn btn-sm btn-primary" onclick="manageCourse('${course.id}')">Управление</button>
            </div>
        </div>
    `).join('');
}

function showCreateCourseForm() {
    document.getElementById('createCourseForm').style.display = 'block';
}

function hideCreateCourseForm() {
    document.getElementById('createCourseForm').style.display = 'none';
}

async function createCourse(event) {
    event.preventDefault();
    
    const title = document.getElementById('courseTitle').value;
    const description = document.getElementById('courseDescription').value;
    
    try {
        const response = await fetch(`${API_BASE_URL}/courses`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${currentToken}`
            },
            body: JSON.stringify({ title, description })
        });
        
        if (!response.ok) throw new Error('Failed to create course');
        
        alert('✅ Курс успешно создан!');
        hideCreateCourseForm();
        loadTeacherCourses();
        
        document.getElementById('courseTitle').value = '';
        document.getElementById('courseDescription').value = '';
    } catch (error) {
        alert('Ошибка создания курса: ' + error.message);
    }
}

async function manageCourse(courseId) {
    currentCourseId = courseId;
    
    try {
        const response = await fetch(`${API_BASE_URL}/courses/${courseId}`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to load course');
        
        const course = await response.json();
        
        const modulesResponse = await fetch(`${API_BASE_URL}/courses/${courseId}/modules`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        const modules = modulesResponse.ok ? await modulesResponse.json() : [];
        
        let content = `
            <div class="course-management">
                <h3>${escapeHtml(course.title)}</h3>
                <p>${escapeHtml(course.description || 'Нет описания')}</p>
                <div class="course-code">🔑 Код курса: ${course.code}</div>
                
                <div class="section-header">
                    <h4>📦 Модули</h4>
                    <button class="btn btn-primary btn-sm" onclick="showCreateModuleForm()">+ Добавить модуль</button>
                </div>
                <div id="modulesList">
        `;
        
        if (modules.length === 0) {
            content += '<div class="loading">Нет модулей. Создайте первый!</div>';
        } else {
            for (const module of modules) {
                content += `
                    <div class="module-item">
                        <div class="module-header">
                            <strong>📘 ${escapeHtml(module.title)}</strong>
                            <div>
                                <button class="btn btn-sm btn-outline" onclick="editModule('${module.id}')">✏️</button>
                                <button class="btn btn-sm btn-danger" onclick="deleteModule('${module.id}')">🗑️</button>
                            </div>
                        </div>
                        <p>${escapeHtml(module.description || '')}</p>
                        <div class="section-header sub">
                            <span>📖 Уроки</span>
                            <button class="btn btn-sm btn-outline" onclick="showCreateLessonForm('${module.id}')">+ Добавить урок</button>
                        </div>
                        <div id="lessons-${module.id}">
                `;
                
                const lessonsResponse = await fetch(`${API_BASE_URL}/modules/${module.id}/lessons`, {
                    headers: { 'Authorization': `Bearer ${currentToken}` }
                });
                
                if (lessonsResponse.ok) {
                    const lessons = await lessonsResponse.json();
                    for (const lesson of lessons) {
                        content += `
                            <div class="lesson-item">
                                <span>📄 ${escapeHtml(lesson.title)}</span>
                                <div>
                                    <button class="btn btn-sm btn-outline" onclick="editLesson('${lesson.id}')">✏️</button>
                                    <button class="btn btn-sm btn-danger" onclick="deleteLesson('${lesson.id}')">🗑️</button>
                                    <button class="btn btn-sm btn-primary" onclick="manageAssignments('${lesson.id}')">📝 Задания</button>
                                </div>
                            </div>
                        `;
                    }
                }
                
                content += `</div></div>`;
            }
        }
        
        content += `</div></div>`;
        
        document.getElementById('modalTitle').textContent = `Управление курсом: ${course.title}`;
        document.getElementById('modalBody').innerHTML = content;
        document.getElementById('courseModal').style.display = 'flex';
        
    } catch (error) {
        alert('Ошибка загрузки курса');
    }
}

// ============ MODULE CRUD ============
async function showCreateModuleForm() {
    const content = `
        <h3>➕ Создание модуля</h3>
        <form onsubmit="createModule(event)">
            <div class="form-group">
                <label>Название модуля</label>
                <input type="text" id="moduleTitle" required>
            </div>
            <div class="form-group">
                <label>Описание</label>
                <textarea id="moduleDescription" rows="3"></textarea>
            </div>
            <div class="form-group">
                <label>Порядок</label>
                <input type="number" id="moduleOrder" value="0">
            </div>
            <div class="form-actions">
                <button type="submit" class="btn btn-primary">Создать</button>
                <button type="button" class="btn btn-outline" onclick="closeModal()">Отмена</button>
            </div>
        </form>
    `;
    
    document.getElementById('modalTitle').textContent = 'Новый модуль';
    document.getElementById('modalBody').innerHTML = content;
}

async function createModule(event) {
    event.preventDefault();
    
    const title = document.getElementById('moduleTitle').value;
    const description = document.getElementById('moduleDescription').value;
    const order_index = parseInt(document.getElementById('moduleOrder').value) || 0;
    
    try {
        const response = await fetch(`${API_BASE_URL}/modules`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${currentToken}`
            },
            body: JSON.stringify({ course_id: currentCourseId, title, description, order_index })
        });
        
        if (!response.ok) throw new Error('Failed to create module');
        
        alert('✅ Модуль создан!');
        closeModal();
        manageCourse(currentCourseId);
    } catch (error) {
        alert('Ошибка создания модуля: ' + error.message);
    }
}

async function editModule(moduleId) {
    try {
        const response = await fetch(`${API_BASE_URL}/modules/${moduleId}`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to load module');
        
        const module = await response.json();
        
        const content = `
            <h3>✏️ Редактирование модуля</h3>
            <form onsubmit="updateModule(event, '${moduleId}')">
                <div class="form-group">
                    <label>Название модуля</label>
                    <input type="text" id="moduleTitle" value="${escapeHtml(module.title)}" required>
                </div>
                <div class="form-group">
                    <label>Описание</label>
                    <textarea id="moduleDescription" rows="3">${escapeHtml(module.description || '')}</textarea>
                </div>
                <div class="form-group">
                    <label>Порядок</label>
                    <input type="number" id="moduleOrder" value="${module.order_index}">
                </div>
                <div class="form-actions">
                    <button type="submit" class="btn btn-primary">Сохранить</button>
                    <button type="button" class="btn btn-outline" onclick="closeModal()">Отмена</button>
                </div>
            </form>
        `;
        
        document.getElementById('modalTitle').textContent = 'Редактирование модуля';
        document.getElementById('modalBody').innerHTML = content;
        
    } catch (error) {
        alert('Ошибка загрузки модуля');
    }
}

async function updateModule(event, moduleId) {
    event.preventDefault();
    
    const title = document.getElementById('moduleTitle').value;
    const description = document.getElementById('moduleDescription').value;
    const order_index = parseInt(document.getElementById('moduleOrder').value) || 0;
    
    try {
        const response = await fetch(`${API_BASE_URL}/modules/${moduleId}`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${currentToken}`
            },
            body: JSON.stringify({ title, description, order_index })
        });
        
        if (!response.ok) throw new Error('Failed to update module');
        
        alert('✅ Модуль обновлён!');
        closeModal();
        manageCourse(currentCourseId);
    } catch (error) {
        alert('Ошибка обновления модуля: ' + error.message);
    }
}

async function deleteModule(moduleId) {
    if (!confirm('⚠️ Удалить модуль и все уроки в нём? Это действие необратимо!')) return;
    
    try {
        const response = await fetch(`${API_BASE_URL}/modules/${moduleId}`, {
            method: 'DELETE',
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to delete module');
        
        alert('🗑️ Модуль удалён');
        manageCourse(currentCourseId);
    } catch (error) {
        alert('Ошибка удаления модуля: ' + error.message);
    }
}

// ============ LESSON CRUD ============
async function showCreateLessonForm(moduleId) {
    const content = `
        <h3>➕ Создание урока</h3>
        <form onsubmit="createLesson(event, '${moduleId}')">
            <div class="form-group">
                <label>Название урока</label>
                <input type="text" id="lessonTitle" required>
            </div>
            <div class="form-group">
                <label>Содержание</label>
                <textarea id="lessonContent" rows="10" placeholder="Текст урока..."></textarea>
            </div>
            <div class="form-group">
                <label>Тип контента</label>
                <select id="lessonType">
                    <option value="text">📝 Текст</option>
                    <option value="video">🎥 Видео</option>
                    <option value="pdf">📄 PDF</option>
                </select>
            </div>
            <div class="form-group">
                <label>Порядок</label>
                <input type="number" id="lessonOrder" value="0">
            </div>
            <div class="form-actions">
                <button type="submit" class="btn btn-primary">Создать</button>
                <button type="button" class="btn btn-outline" onclick="closeModal()">Отмена</button>
            </div>
        </form>
    `;
    
    document.getElementById('modalTitle').textContent = 'Новый урок';
    document.getElementById('modalBody').innerHTML = content;
}

async function createLesson(event, moduleId) {
    event.preventDefault();
    
    const title = document.getElementById('lessonTitle').value;
    const content_text = document.getElementById('lessonContent').value;
    const content_type = document.getElementById('lessonType').value;
    const order_index = parseInt(document.getElementById('lessonOrder').value) || 0;
    
    try {
        const response = await fetch(`${API_BASE_URL}/lessons`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${currentToken}`
            },
            body: JSON.stringify({ module_id: moduleId, title, content_text, content_type, order_index })
        });
        
        if (!response.ok) throw new Error('Failed to create lesson');
        
        alert('✅ Урок создан!');
        closeModal();
        manageCourse(currentCourseId);
    } catch (error) {
        alert('Ошибка создания урока: ' + error.message);
    }
}

async function editLesson(lessonId) {
    try {
        const response = await fetch(`${API_BASE_URL}/lessons/${lessonId}`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to load lesson');
        
        const lesson = await response.json();
        
        const content = `
            <h3>✏️ Редактирование урока</h3>
            <form onsubmit="updateLesson(event, '${lessonId}')">
                <div class="form-group">
                    <label>Название урока</label>
                    <input type="text" id="lessonTitle" value="${escapeHtml(lesson.title)}" required>
                </div>
                <div class="form-group">
                    <label>Содержание</label>
                    <textarea id="lessonContent" rows="10">${escapeHtml(lesson.content_text || '')}</textarea>
                </div>
                <div class="form-group">
                    <label>Тип контента</label>
                    <select id="lessonType">
                        <option value="text" ${lesson.content_type === 'text' ? 'selected' : ''}>📝 Текст</option>
                        <option value="video" ${lesson.content_type === 'video' ? 'selected' : ''}>🎥 Видео</option>
                        <option value="pdf" ${lesson.content_type === 'pdf' ? 'selected' : ''}>📄 PDF</option>
                    </select>
                </div>
                <div class="form-group">
                    <label>Порядок</label>
                    <input type="number" id="lessonOrder" value="${lesson.order_index}">
                </div>
                <div class="form-actions">
                    <button type="submit" class="btn btn-primary">Сохранить</button>
                    <button type="button" class="btn btn-outline" onclick="closeModal()">Отмена</button>
                </div>
            </form>
        `;
        
        document.getElementById('modalTitle').textContent = 'Редактирование урока';
        document.getElementById('modalBody').innerHTML = content;
        
    } catch (error) {
        alert('Ошибка загрузки урока');
    }
}

async function updateLesson(event, lessonId) {
    event.preventDefault();
    
    const title = document.getElementById('lessonTitle').value;
    const content_text = document.getElementById('lessonContent').value;
    const content_type = document.getElementById('lessonType').value;
    const order_index = parseInt(document.getElementById('lessonOrder').value) || 0;
    
    try {
        const response = await fetch(`${API_BASE_URL}/lessons/${lessonId}`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${currentToken}`
            },
            body: JSON.stringify({ title, content_text, content_type, order_index })
        });
        
        if (!response.ok) throw new Error('Failed to update lesson');
        
        alert('✅ Урок обновлён!');
        closeModal();
        manageCourse(currentCourseId);
    } catch (error) {
        alert('Ошибка обновления урока: ' + error.message);
    }
}

async function deleteLesson(lessonId) {
    if (!confirm('⚠️ Удалить урок и все задания в нём? Это действие необратимо!')) return;
    
    try {
        const response = await fetch(`${API_BASE_URL}/lessons/${lessonId}`, {
            method: 'DELETE',
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to delete lesson');
        
        alert('🗑️ Урок удалён');
        manageCourse(currentCourseId);
    } catch (error) {
        alert('Ошибка удаления урока: ' + error.message);
    }
}

// ============ ASSIGNMENT MANAGEMENT ============
async function manageAssignments(lessonId) {
    try {
        const response = await fetch(`${API_BASE_URL}/lessons/${lessonId}`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to load lesson');
        
        const lesson = await response.json();
        
        const assignmentsResponse = await fetch(`${API_BASE_URL}/assignments/lesson/${lessonId}`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        const assignments = assignmentsResponse.ok ? await assignmentsResponse.json() : [];
        
        let content = `
            <div>
                <h3>📖 ${escapeHtml(lesson.title)}</h3>
                <div class="section-header">
                    <h4>📝 Задания</h4>
                    <button class="btn btn-primary btn-sm" onclick="showCreateAssignmentForm('${lessonId}')">+ Добавить задание</button>
                </div>
                <div id="assignmentsList">
        `;
        
        if (assignments.length === 0) {
            content += '<div class="loading">Нет заданий. Создайте первое!</div>';
        } else {
            for (const assignment of assignments) {
                content += `
                    <div class="assignment-item">
                        <div class="assignment-header">
                            <strong>📝 ${escapeHtml(assignment.title)}</strong>
                            <div>
                                <button class="btn btn-sm btn-outline" onclick="editAssignment('${assignment.id}')">✏️</button>
                                <button class="btn btn-sm btn-danger" onclick="deleteAssignment('${assignment.id}')">🗑️</button>
                            </div>
                        </div>
                        <p>${escapeHtml(assignment.description)}</p>
                        <p><strong>Язык:</strong> ${assignment.language} | <strong>Макс. балл:</strong> ${assignment.max_score}</p>
                    </div>
                `;
            }
        }
        
        content += `</div></div>`;
        
        document.getElementById('modalTitle').textContent = 'Управление заданиями';
        document.getElementById('modalBody').innerHTML = content;
        document.getElementById('courseModal').style.display = 'flex';
        
    } catch (error) {
        alert('Ошибка загрузки заданий');
    }
}

async function showCreateAssignmentForm(lessonId) {
    const content = `
        <h3>➕ Создание задания</h3>
        <form onsubmit="createAssignment(event, '${lessonId}')">
            <div class="form-group">
                <label>Название задания</label>
                <input type="text" id="assignmentTitle" required>
            </div>
            <div class="form-group">
                <label>Описание</label>
                <textarea id="assignmentDescription" rows="3" required></textarea>
            </div>
            <div class="form-group">
                <label>Язык программирования</label>
                <select id="assignmentLanguage">
                    <option value="python">🐍 Python</option>
                    <option value="javascript">📜 JavaScript</option>
                    <option value="java">☕ Java</option>
                    <option value="go">🐹 Go</option>
                </select>
            </div>
            <div class="form-group">
                <label>Тесты (JSON)</label>
                <textarea id="assignmentTests" rows="5" required>[
    {"input": "5", "expected": "10", "weight": 1},
    {"input": "10", "expected": "20", "weight": 1}
]</textarea>
                <small>Формат: массив объектов с полями input, expected, weight</small>
            </div>
            <div class="form-group">
                <label>Максимальный балл</label>
                <input type="number" id="assignmentMaxScore" value="100">
            </div>
            <div class="form-group">
                <label>Лимит времени (сек)</label>
                <input type="number" id="assignmentTimeLimit" value="5">
            </div>
            <div class="form-group">
                <label>Лимит памяти (MB)</label>
                <input type="number" id="assignmentMemoryLimit" value="256">
            </div>
            <div class="form-actions">
                <button type="submit" class="btn btn-primary">Создать</button>
                <button type="button" class="btn btn-outline" onclick="closeModal()">Отмена</button>
            </div>
        </form>
    `;
    
    document.getElementById('modalTitle').textContent = 'Новое задание';
    document.getElementById('modalBody').innerHTML = content;
}

async function createAssignment(event, lessonId) {
    event.preventDefault();
    
    const title = document.getElementById('assignmentTitle').value;
    const description = document.getElementById('assignmentDescription').value;
    const language = document.getElementById('assignmentLanguage').value;
    const tests_json = JSON.parse(document.getElementById('assignmentTests').value);
    const max_score = parseInt(document.getElementById('assignmentMaxScore').value);
    const time_limit = parseInt(document.getElementById('assignmentTimeLimit').value);
    const memory_limit = parseInt(document.getElementById('assignmentMemoryLimit').value);
    
    try {
        const response = await fetch(`${API_BASE_URL}/assignments`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${currentToken}`
            },
            body: JSON.stringify({ lesson_id: lessonId, title, description, language, tests_json, max_score, time_limit, memory_limit })
        });
        
        if (!response.ok) throw new Error('Failed to create assignment');
        
        alert('✅ Задание создано!');
        closeModal();
        manageAssignments(lessonId);
    } catch (error) {
        alert('Ошибка создания задания: ' + error.message);
    }
}

async function editAssignment(assignmentId) {
    try {
        const response = await fetch(`${API_BASE_URL}/assignments/${assignmentId}`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to load assignment');
        
        const assignment = await response.json();
        
        const content = `
            <h3>✏️ Редактирование задания</h3>
            <form onsubmit="updateAssignment(event, '${assignmentId}')">
                <div class="form-group">
                    <label>Название задания</label>
                    <input type="text" id="assignmentTitle" value="${escapeHtml(assignment.title)}" required>
                </div>
                <div class="form-group">
                    <label>Описание</label>
                    <textarea id="assignmentDescription" rows="3" required>${escapeHtml(assignment.description)}</textarea>
                </div>
                <div class="form-group">
                    <label>Язык программирования</label>
                    <select id="assignmentLanguage">
                        <option value="python" ${assignment.language === 'python' ? 'selected' : ''}>🐍 Python</option>
                        <option value="javascript" ${assignment.language === 'javascript' ? 'selected' : ''}>📜 JavaScript</option>
                        <option value="java" ${assignment.language === 'java' ? 'selected' : ''}>☕ Java</option>
                        <option value="go" ${assignment.language === 'go' ? 'selected' : ''}>🐹 Go</option>
                    </select>
                </div>
                <div class="form-group">
                    <label>Тесты (JSON)</label>
                    <textarea id="assignmentTests" rows="5" required>${assignment.tests_json}</textarea>
                </div>
                <div class="form-group">
                    <label>Максимальный балл</label>
                    <input type="number" id="assignmentMaxScore" value="${assignment.max_score}">
                </div>
                <div class="form-group">
                    <label>Лимит времени (сек)</label>
                    <input type="number" id="assignmentTimeLimit" value="${assignment.time_limit}">
                </div>
                <div class="form-group">
                    <label>Лимит памяти (MB)</label>
                    <input type="number" id="assignmentMemoryLimit" value="${assignment.memory_limit}">
                </div>
                <div class="form-actions">
                    <button type="submit" class="btn btn-primary">Сохранить</button>
                    <button type="button" class="btn btn-outline" onclick="closeModal()">Отмена</button>
                </div>
            </form>
        `;
        
        document.getElementById('modalTitle').textContent = 'Редактирование задания';
        document.getElementById('modalBody').innerHTML = content;
        
    } catch (error) {
        alert('Ошибка загрузки задания');
    }
}

async function updateAssignment(event, assignmentId) {
    event.preventDefault();
    
    const title = document.getElementById('assignmentTitle').value;
    const description = document.getElementById('assignmentDescription').value;
    const language = document.getElementById('assignmentLanguage').value;
    const tests_json = JSON.parse(document.getElementById('assignmentTests').value);
    const max_score = parseInt(document.getElementById('assignmentMaxScore').value);
    const time_limit = parseInt(document.getElementById('assignmentTimeLimit').value);
    const memory_limit = parseInt(document.getElementById('assignmentMemoryLimit').value);
    
    try {
        const response = await fetch(`${API_BASE_URL}/assignments/${assignmentId}`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${currentToken}`
            },
            body: JSON.stringify({ title, description, language, tests_json, max_score, time_limit, memory_limit })
        });
        
        if (!response.ok) throw new Error('Failed to update assignment');
        
        alert('✅ Задание обновлено!');
        closeModal();
        
        const assignment = await fetch(`${API_BASE_URL}/assignments/${assignmentId}`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        const updated = await assignment.json();
        manageAssignments(updated.lesson_id);
    } catch (error) {
        alert('Ошибка обновления задания: ' + error.message);
    }
}

async function deleteAssignment(assignmentId) {
    if (!confirm('⚠️ Удалить задание? Все решения студентов будут удалены!')) return;
    
    try {
        const response = await fetch(`${API_BASE_URL}/assignments/${assignmentId}`, {
            method: 'DELETE',
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to delete assignment');
        
        alert('🗑️ Задание удалено');
        closeModal();
    } catch (error) {
        alert('Ошибка удаления задания: ' + error.message);
    }
}

// ============ STUDENT FUNCTIONS ============
async function loadStudentCourses() {
    try {
        const response = await fetch(`${API_BASE_URL}/courses/my`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to load courses');
        
        const courses = await response.json();
        displayStudentCourses(courses);
    } catch (error) {
        console.error('Error loading courses:', error);
        document.getElementById('studentCourses').innerHTML = '<div class="loading">Ошибка загрузки курсов</div>';
    }
}

function displayStudentCourses(courses) {
    const container = document.getElementById('studentCourses');
    
    if (courses.length === 0) {
        container.innerHTML = '<div class="loading">📭 Вы пока не записаны ни на один курс. Используйте код курса для присоединения!</div>';
        return;
    }
    
    container.innerHTML = courses.map(course => `
        <div class="course-card" onclick="viewCourse('${course.id}')">
            <h3>${escapeHtml(course.title)}</h3>
            <p>${escapeHtml(course.description || 'Нет описания')}</p>
            <div class="course-meta">
                <span>👨‍🏫 ${escapeHtml(course.teacher?.full_name || 'Unknown')}</span>
                <span>📚 Модули</span>
            </div>
        </div>
    `).join('');
}

function showJoinCourseForm() {
    document.getElementById('joinCourseForm').style.display = 'block';
}

function hideJoinCourseForm() {
    document.getElementById('joinCourseForm').style.display = 'none';
}

async function joinCourse(event) {
    event.preventDefault();
    
    const code = document.getElementById('courseCode').value;
    
    try {
        const response = await fetch(`${API_BASE_URL}/student/courses/${code}/join`, {
            method: 'POST',
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to join course');
        
        alert('✅ Вы успешно присоединились к курсу!');
        hideJoinCourseForm();
        loadStudentCourses();
        
        document.getElementById('courseCode').value = '';
    } catch (error) {
        alert('Ошибка присоединения: ' + error.message);
    }
}

async function viewCourse(courseId) {
    try {
        const response = await fetch(`${API_BASE_URL}/courses/${courseId}`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to load course');
        
        const course = await response.json();
        
        const modulesResponse = await fetch(`${API_BASE_URL}/courses/${courseId}/modules`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        const modules = modulesResponse.ok ? await modulesResponse.json() : [];
        
        let content = `
            <div class="course-view">
                <h3>${escapeHtml(course.title)}</h3>
                <p>${escapeHtml(course.description || 'Нет описания')}</p>
                <div class="modules-list">
        `;
        
        for (const module of modules) {
            content += `
                <div class="module-card">
                    <h4>📦 ${escapeHtml(module.title)}</h4>
                    <p>${escapeHtml(module.description || '')}</p>
                    <div class="lessons-list">
            `;
            
            const lessonsResponse = await fetch(`${API_BASE_URL}/modules/${module.id}/lessons`, {
                headers: { 'Authorization': `Bearer ${currentToken}` }
            });
            
            if (lessonsResponse.ok) {
                const lessons = await lessonsResponse.json();
                for (const lesson of lessons) {
                    content += `
                        <div class="lesson-item" onclick="viewLesson('${lesson.id}')">
                            📖 ${escapeHtml(lesson.title)}
                        </div>
                    `;
                }
            }
            
            content += `</div></div>`;
        }
        
        if (modules.length === 0) {
            content += '<div class="loading">В этом курсе пока нет модулей</div>';
        }
        
        content += `</div></div>`;
        
        document.getElementById('modalTitle').textContent = course.title;
        document.getElementById('modalBody').innerHTML = content;
        document.getElementById('courseModal').style.display = 'flex';
        
    } catch (error) {
        alert('Ошибка загрузки курса');
    }
}

async function viewLesson(lessonId) {
    try {
        const response = await fetch(`${API_BASE_URL}/lessons/${lessonId}`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to load lesson');
        
        const lesson = await response.json();
        
        const assignmentsResponse = await fetch(`${API_BASE_URL}/assignments/lesson/${lessonId}`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        const assignments = assignmentsResponse.ok ? await assignmentsResponse.json() : [];
        
        let content = `
            <div class="lesson-view">
                <h3>${escapeHtml(lesson.title)}</h3>
                <div class="lesson-content">
                    <p>${escapeHtml(lesson.content_text || 'Нет содержания')}</p>
                </div>
                <div class="section-header">
                    <h4>📝 Задания</h4>
                </div>
                <div class="assignments-list">
        `;
        
        for (const assignment of assignments) {
            content += `
                <div class="assignment-card">
                    <h4>${escapeHtml(assignment.title)}</h4>
                    <p>${escapeHtml(assignment.description)}</p>
                    <p><strong>Язык:</strong> ${assignment.language} | <strong>Макс. балл:</strong> ${assignment.max_score}</p>
                    <button class="btn btn-primary btn-sm" onclick="openCodingInterface('${assignment.id}')">💻 Решать задание</button>
                </div>
            `;
        }
        
        if (assignments.length === 0) {
            content += '<div class="loading">В этом уроке пока нет заданий</div>';
        }
        
        content += `</div></div>`;
        
        document.getElementById('modalTitle').textContent = lesson.title;
        document.getElementById('modalBody').innerHTML = content;
        document.getElementById('courseModal').style.display = 'flex';
        
    } catch (error) {
        alert('Ошибка загрузки урока');
    }
}

// ============ CODING INTERFACE ============
async function openCodingInterface(assignmentId) {
    try {
        const response = await fetch(`${API_BASE_URL}/assignments/${assignmentId}`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) throw new Error('Failed to load assignment');
        
        const assignment = await response.json();
        
        // Get user's submissions for this assignment
        const submissionsResponse = await fetch(`${API_BASE_URL}/assignments/${assignmentId}/submissions/my`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        const submissions = submissionsResponse.ok ? await submissionsResponse.json() : [];
        
        // Generate starter code based on language
        const starterCode = getStarterCode(assignment.language);
        
        const content = `
            <div class="coding-interface">
                <div class="coding-sidebar">
                    <div class="assignment-info">
                        <h3>${escapeHtml(assignment.title)}</h3>
                        <p><strong>📝 Описание:</strong> ${escapeHtml(assignment.description)}</p>
                        <p><strong>🐍 Язык:</strong> ${assignment.language}</p>
                        <p><strong>⏱️ Лимит времени:</strong> ${assignment.time_limit} сек</p>
                        <p><strong>💾 Лимит памяти:</strong> ${assignment.memory_limit} MB</p>
                        <p><strong>🎯 Макс. балл:</strong> ${assignment.max_score}</p>
                    </div>
                    <div class="test-info">
                        <h4>🧪 Тесты</h4>
                        <pre id="testCasesPreview">Загрузка тестов...</pre>
                    </div>
                </div>
                <div class="coding-main">
                    <div class="editor-container">
                        <textarea id="codeEditor"></textarea>
                    </div>
                    <div class="coding-actions">
                        <button class="btn btn-primary" onclick="runTestsFromCoding('${assignmentId}')">▶ Запустить тесты</button>
                        <button class="btn btn-success" onclick="submitSolutionFromCoding('${assignmentId}')">📤 Отправить решение</button>
                    </div>
                    <div id="testResults" style="display: none;"></div>
                    <div id="submissionsList" class="submissions-list">
                        <h4>📋 Мои решения</h4>
                    </div>
                </div>
            </div>
        `;
        
        document.getElementById('codingTitle').textContent = `💻 ${assignment.title}`;
        document.getElementById('codingContent').innerHTML = content;
        document.getElementById('codingModal').style.display = 'flex';
        
        // Initialize CodeMirror
        setTimeout(() => {
            codeEditor = CodeMirror.fromTextArea(document.getElementById('codeEditor'), {
                lineNumbers: true,
                mode: languageModes[assignment.language] || 'text',
                theme: 'dracula',
                autoCloseBrackets: true,
                matchBrackets: true,
                indentUnit: 4,
                tabSize: 4,
                lineWrapping: true,
                value: starterCode
            });
        }, 100);
        
        // Load test cases preview
        loadTestCasesPreview(assignment.tests_json);
        
        // Load submissions
        loadSubmissionsList(assignmentId, submissions);
        
    } catch (error) {
        alert('Ошибка загрузки задания: ' + error.message);
    }
}

function getStarterCode(language) {
    const starters = {
        python: `def solve(input_data):
    # Ваш код здесь
    # input_data - входные данные (строка)
    # Верните результат в виде строки
    return str(int(input_data) * 2)  # Пример: удвоение числа`,
        
        javascript: `function solve(input) {
    // Ваш код здесь
    // input - входные данные (строка)
    // Верните результат в виде строки
    return String(parseInt(input) * 2); // Пример: удвоение числа
}`,
        
        java: `public class Solution {
    public static String solve(String input) {
        // Ваш код здесь
        // input - входные данные (строка)
        // Верните результат в виде строки
        return String.valueOf(Integer.parseInt(input) * 2); // Пример: удвоение числа
    }
}`,
        
        go: `package main

func solve(input string) string {
    // Ваш код здесь
    // input - входные данные (строка)
    // Верните результат в виде строки
    
    // Пример: удвоение числа
    n := 0
    for _, c := range input {
        if c >= '0' && c <= '9' {
            n = n*10 + int(c-'0')
        }
    }
    return string(rune(n*2 + '0'))
}`
    };
    
    return starters[language] || starters.python;
}

async function loadTestCasesPreview(testsJson) {
    try {
        const tests = JSON.parse(testsJson);
        const preview = document.getElementById('testCasesPreview');
        
        if (tests && tests.length > 0) {
            preview.innerHTML = tests.map((test, i) => 
                `📌 Тест ${i + 1}:\n   Вход: ${test.input}\n   Ожидаемый вывод: ${test.expected}\n`
            ).join('\n');
        } else {
            preview.innerHTML = 'Нет тестов для отображения';
        }
    } catch (error) {
        document.getElementById('testCasesPreview').innerHTML = 'Ошибка загрузки тестов';
    }
}

async function loadSubmissionsList(assignmentId, submissions) {
    const container = document.getElementById('submissionsList');
    
    if (!submissions || submissions.length === 0) {
        container.innerHTML = '<h4>📋 Мои решения</h4><div class="loading">У вас пока нет решений</div>';
        return;
    }
    
    container.innerHTML = '<h4>📋 Мои решения</h4>' + submissions.map(sub => `
        <div class="submission-item">
            <div class="submission-header">
                <span>📅 ${new Date(sub.created_at).toLocaleString()}</span>
                <span class="score-badge ${sub.score >= 70 ? 'success' : (sub.score >= 40 ? 'warning' : 'danger')}">
                    🎯 ${sub.score ?? '—'}/${sub.assignment?.max_score ?? 100}
                </span>
            </div>
            <div class="submission-status status-${sub.status}">
                ${sub.status === 'completed' ? '✅ Проверено' : (sub.status === 'running' ? '⏳ Проверяется...' : '❌ Ошибка')}
            </div>
            ${sub.result_json ? `<details><summary>📊 Детали тестов</summary><pre>${JSON.stringify(JSON.parse(sub.result_json), null, 2)}</pre></details>` : ''}
        </div>
    `).join('');
}

async function runTestsFromCoding(assignmentId) {
    const code = codeEditor.getValue();
    const resultsDiv = document.getElementById('testResults');
    
    if (!code.trim()) {
        alert('Введите код для тестирования');
        return;
    }
    
    resultsDiv.style.display = 'block';
    resultsDiv.innerHTML = '<div class="loading">🧪 Запуск тестов...</div>';
    
    try {
        const response = await fetch(`${API_BASE_URL}/assignments/${assignmentId}/run-tests`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${currentToken}`
            },
            body: JSON.stringify({ code })
        });
        
        if (!response.ok) throw new Error('Failed to run tests');
        
        const result = await response.json();
        
        if (result.success && result.test_results) {
            resultsDiv.innerHTML = `
                <div class="results-panel">
                    <h4>📊 Результаты тестов</h4>
                    <div class="test-summary">
                        <strong>Пройдено:</strong> ${result.passed_tests}/${result.total_tests}
                        <strong style="margin-left: 20px;">Оценка:</strong> ${result.score}
                    </div>
                    ${result.test_results.map(tr => `
                        <div class="test-result ${tr.passed ? 'passed' : 'failed'}">
                            <div class="test-name">${tr.test_name}</div>
                            <div class="test-details">
                                ${!tr.passed ? `Ожидалось: ${tr.expected}<br>Получено: ${tr.got}` : '✓ Пройден'}
                            </div>
                        </div>
                    `).join('')}
                </div>
            `;
        } else {
            resultsDiv.innerHTML = `
                <div class="results-panel" style="background: #ffebee;">
                    <h4>❌ Ошибка выполнения</h4>
                    <pre>${result.output || result.errors?.join('\n')}</pre>
                </div>
            `;
        }
    } catch (error) {
        resultsDiv.innerHTML = `
            <div class="results-panel" style="background: #ffebee;">
                <h4>❌ Ошибка</h4>
                <p>${error.message}</p>
            </div>
        `;
    }
}

async function submitSolutionFromCoding(assignmentId) {
    const code = codeEditor.getValue();
    
    if (!code.trim()) {
        alert('Введите код для отправки');
        return;
    }
    
    try {
        const response = await fetch(`${API_BASE_URL}/assignments/${assignmentId}/submit`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${currentToken}`
            },
            body: JSON.stringify({ code, event_logs: [] })
        });
        
        if (!response.ok) throw new Error('Failed to submit');
        
        const submission = await response.json();
        alert(`✅ Решение отправлено! ID: ${submission.id}\nОжидайте проверки...`);
        
        // Refresh submissions after 3 seconds
        setTimeout(() => {
            refreshSubmissions(assignmentId);
        }, 3000);
        
    } catch (error) {
        alert('Ошибка отправки решения: ' + error.message);
    }
}

async function refreshSubmissions(assignmentId) {
    try {
        const response = await fetch(`${API_BASE_URL}/assignments/${assignmentId}/submissions/my`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (response.ok) {
            const submissions = await response.json();
            loadSubmissionsList(assignmentId, submissions);
            
            // Check if any submission is completed and show result
            const completed = submissions.find(s => s.status === 'completed');
            if (completed) {
                alert(`🎉 Решение проверено! Оценка: ${completed.score}`);
            }
        }
    } catch (error) {
        console.error('Error refreshing submissions:', error);
    }
}

// ============ UTILITIES ============
function escapeHtml(str) {
    if (!str) return '';
    return str.replace(/[&<>]/g, function(m) {
        if (m === '&') return '&amp;';
        if (m === '<') return '&lt;';
        if (m === '>') return '&gt;';
        return m;
    });
}

function closeModal() {
    document.getElementById('courseModal').style.display = 'none';
}

function closeCodingModal() {
    document.getElementById('codingModal').style.display = 'none';
    if (codeEditor) {
        codeEditor = null;
    }
}

// Initialize on page load
document.addEventListener('DOMContentLoaded', () => {
    const token = localStorage.getItem('token');
    const user = localStorage.getItem('user');
    
    if (token && user) {
        currentToken = token;
        currentUser = JSON.parse(user);
        showDashboard();
    } else {
        showLoginForm();
    }
});