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

// ============ NOTIFICATION ============
function showToast(message, type = 'success') {
    const toast = document.getElementById('toast');
    toast.textContent = message;
    toast.className = `toast ${type}`;
    toast.style.display = 'block';
    setTimeout(() => {
        toast.style.display = 'none';
    }, 3000);
}

// ============ AUTHENTICATION ============
function showLoginForm() {
    document.getElementById('loginCard').style.display = 'block';
    document.getElementById('registerCard').style.display = 'none';
    document.getElementById('authContainer').style.display = 'flex';
    document.getElementById('dashboardContainer').style.display = 'none';
}

function showRegisterForm() {
    document.getElementById('loginCard').style.display = 'none';
    document.getElementById('registerCard').style.display = 'block';
    document.getElementById('authContainer').style.display = 'flex';
    document.getElementById('dashboardContainer').style.display = 'none';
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
        
        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.error || 'Login failed');
        }
        
        const data = await response.json();
        currentUser = data.user;
        currentToken = data.access_token;
        
        localStorage.setItem('token', currentToken);
        localStorage.setItem('user', JSON.stringify(currentUser));
        
        showToast(`Добро пожаловать, ${currentUser.full_name}!`, 'success');
        showDashboard();
    } catch (error) {
        showToast(error.message, 'error');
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
        
        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.error || 'Registration failed');
        }
        
        const data = await response.json();
        currentUser = data.user;
        currentToken = data.access_token;
        
        localStorage.setItem('token', currentToken);
        localStorage.setItem('user', JSON.stringify(currentUser));
        
        showToast('Регистрация успешна!', 'success');
        showDashboard();
    } catch (error) {
        showToast(error.message, 'error');
    }
}

function logout() {
    currentUser = null;
    currentToken = null;
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    
    document.getElementById('authButtons').style.display = 'flex';
    document.getElementById('userProfile').style.display = 'none';
    document.getElementById('authContainer').style.display = 'flex';
    document.getElementById('dashboardContainer').style.display = 'none';
    
    showToast('Вы вышли из системы', 'success');
    showLoginForm();
}

function showDashboard() {
    document.getElementById('authContainer').style.display = 'none';
    document.getElementById('dashboardContainer').style.display = 'block';
    document.getElementById('authButtons').style.display = 'none';
    document.getElementById('userProfile').style.display = 'flex';
    
    const userName = document.getElementById('userName');
    const userRoleBadge = document.getElementById('userRoleBadge');
    const userAvatar = document.getElementById('userAvatar');
    
    userName.textContent = currentUser.full_name;
    userRoleBadge.textContent = currentUser.role === 'teacher' ? '👨‍🏫 Преподаватель' : '🎓 Студент';
    userAvatar.textContent = currentUser.full_name.charAt(0).toUpperCase();
    
    if (currentUser.role === 'teacher') {
        document.getElementById('teacherView').style.display = 'block';
        document.getElementById('studentView').style.display = 'none';
        loadTeacherCourses();
    } else {
        document.getElementById('teacherView').style.display = 'none';
        document.getElementById('studentView').style.display = 'block';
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
        showToast('Ошибка загрузки курсов', 'error');
    }
}

function displayTeacherCourses(courses) {
    const container = document.getElementById('teacherCoursesGrid');
    
    if (courses.length === 0) {
        container.innerHTML = `
            <div class="empty-state" style="text-align: center; padding: 3rem;">
                <div style="font-size: 4rem; margin-bottom: 1rem;">📚</div>
                <h3>У вас пока нет курсов</h3>
                <p style="color: #666; margin-bottom: 1.5rem;">Создайте свой первый курс и начните обучать студентов!</p>
                <button class="btn btn-primary" onclick="showCreateCourseForm()">➕ Создать курс</button>
            </div>
        `;
        return;
    }
    
    container.innerHTML = courses.map(course => `
        <div class="course-card">
            <h3>${escapeHtml(course.title)}</h3>
            <p>${escapeHtml(course.description || 'Нет описания')}</p>
            <div class="course-code">🔑 Код курса: ${course.code}</div>
            <div class="course-meta">
                <span>📅 ${new Date(course.created_at).toLocaleDateString()}</span>
                <button class="btn btn-primary btn-sm" onclick="manageCourse('${course.id}')">⚙️ Управление</button>
            </div>
        </div>
    `).join('');
}

function showCreateCourseForm() {
    document.getElementById('createCoursePanel').style.display = 'block';
}

function hideCreateCourseForm() {
    document.getElementById('createCoursePanel').style.display = 'none';
    document.getElementById('courseTitle').value = '';
    document.getElementById('courseDescription').value = '';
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
        
        showToast('✅ Курс успешно создан!', 'success');
        hideCreateCourseForm();
        loadTeacherCourses();
    } catch (error) {
        showToast('❌ Ошибка создания курса', 'error');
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
            <div>
                <h3 style="margin-bottom: 0.5rem;">📚 ${escapeHtml(course.title)}</h3>
                <p style="color: #666; margin-bottom: 1rem;">${escapeHtml(course.description || 'Нет описания')}</p>
                <div style="background: #f0f0f0; padding: 0.5rem 1rem; border-radius: 8px; display: inline-block; margin-bottom: 1.5rem;">
                    🔑 Код курса: <strong>${course.code}</strong>
                </div>
                
                <div style="display: flex; justify-content: space-between; align-items: center; margin: 1.5rem 0 1rem 0;">
                    <h4>📦 Модули курса</h4>
                    <button class="btn btn-primary btn-sm" onclick="showCreateModuleForm()">+ Добавить модуль</button>
                </div>
                <div id="modulesList">
        `;
        
        if (modules.length === 0) {
            content += '<div style="text-align: center; padding: 2rem; color: #999;">Нет модулей. Создайте первый модуль!</div>';
        } else {
            for (const module of modules) {
                content += `
                    <div style="background: #f8f9fa; border-radius: 12px; padding: 1rem; margin-bottom: 1rem;">
                        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 0.5rem;">
                            <strong style="font-size: 1.1rem;">📘 ${escapeHtml(module.title)}</strong>
                            <div>
                                <button class="btn btn-sm btn-outline" onclick="editModule('${module.id}')">✏️</button>
                                <button class="btn btn-sm btn-danger" onclick="deleteModule('${module.id}')">🗑️</button>
                            </div>
                        </div>
                        <p style="color: #666; margin-bottom: 1rem;">${escapeHtml(module.description || '')}</p>
                        <div style="display: flex; justify-content: space-between; align-items: center; margin-top: 0.5rem;">
                            <span>📖 Уроки</span>
                            <button class="btn btn-sm btn-outline" onclick="showCreateLessonForm('${module.id}')">+ Добавить урок</button>
                        </div>
                        <div id="lessons-${module.id}" style="margin-top: 0.75rem;">
                `;
                
                const lessonsResponse = await fetch(`${API_BASE_URL}/modules/${module.id}/lessons`, {
                    headers: { 'Authorization': `Bearer ${currentToken}` }
                });
                
                if (lessonsResponse.ok) {
                    const lessons = await lessonsResponse.json();
                    for (const lesson of lessons) {
                        content += `
                            <div style="background: white; padding: 0.75rem; margin: 0.5rem 0; border-radius: 8px; display: flex; justify-content: space-between; align-items: center;">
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
        showToast('Ошибка загрузки курса', 'error');
    }
}

// ============ MODULE CRUD ============
async function showCreateModuleForm() {
    const content = `
        <h3>➕ Создание модуля</h3>
        <form onsubmit="createModule(event)">
            <div class="input-group">
                <label>Название модуля</label>
                <input type="text" id="moduleTitle" placeholder="Например: Введение в Python" required>
            </div>
            <div class="input-group">
                <label>Описание</label>
                <textarea id="moduleDescription" rows="3" placeholder="Опишите, что будет в этом модуле..."></textarea>
            </div>
            <div class="input-group">
                <label>Порядок отображения</label>
                <input type="number" id="moduleOrder" value="0">
            </div>
            <div class="form-actions">
                <button type="submit" class="btn btn-primary">Создать модуль</button>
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
        
        showToast('✅ Модуль создан!', 'success');
        closeModal();
        manageCourse(currentCourseId);
    } catch (error) {
        showToast('❌ Ошибка создания модуля', 'error');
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
                <div class="input-group">
                    <label>Название модуля</label>
                    <input type="text" id="moduleTitle" value="${escapeHtml(module.title)}" required>
                </div>
                <div class="input-group">
                    <label>Описание</label>
                    <textarea id="moduleDescription" rows="3">${escapeHtml(module.description || '')}</textarea>
                </div>
                <div class="input-group">
                    <label>Порядок отображения</label>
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
        showToast('Ошибка загрузки модуля', 'error');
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
        
        showToast('✅ Модуль обновлён!', 'success');
        closeModal();
        manageCourse(currentCourseId);
    } catch (error) {
        showToast('❌ Ошибка обновления модуля', 'error');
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
        
        showToast('🗑️ Модуль удалён', 'success');
        manageCourse(currentCourseId);
    } catch (error) {
        showToast('❌ Ошибка удаления модуля', 'error');
    }
}

// ============ LESSON CRUD ============
async function showCreateLessonForm(moduleId) {
    const content = `
        <h3>➕ Создание урока</h3>
        <form onsubmit="createLesson(event, '${moduleId}')">
            <div class="input-group">
                <label>Название урока</label>
                <input type="text" id="lessonTitle" placeholder="Например: Переменные и типы данных" required>
            </div>
            <div class="input-group">
                <label>Содержание урока</label>
                <textarea id="lessonContent" rows="10" placeholder="Текст урока..."></textarea>
            </div>
            <div class="input-group">
                <label>Тип контента</label>
                <select id="lessonType">
                    <option value="text">📝 Текст</option>
                    <option value="video">🎥 Видео</option>
                    <option value="pdf">📄 PDF</option>
                </select>
            </div>
            <div class="input-group">
                <label>Порядок отображения</label>
                <input type="number" id="lessonOrder" value="0">
            </div>
            <div class="form-actions">
                <button type="submit" class="btn btn-primary">Создать урок</button>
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
        
        showToast('✅ Урок создан!', 'success');
        closeModal();
        manageCourse(currentCourseId);
    } catch (error) {
        showToast('❌ Ошибка создания урока', 'error');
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
                <div class="input-group">
                    <label>Название урока</label>
                    <input type="text" id="lessonTitle" value="${escapeHtml(lesson.title)}" required>
                </div>
                <div class="input-group">
                    <label>Содержание урока</label>
                    <textarea id="lessonContent" rows="10">${escapeHtml(lesson.content_text || '')}</textarea>
                </div>
                <div class="input-group">
                    <label>Тип контента</label>
                    <select id="lessonType">
                        <option value="text" ${lesson.content_type === 'text' ? 'selected' : ''}>📝 Текст</option>
                        <option value="video" ${lesson.content_type === 'video' ? 'selected' : ''}>🎥 Видео</option>
                        <option value="pdf" ${lesson.content_type === 'pdf' ? 'selected' : ''}>📄 PDF</option>
                    </select>
                </div>
                <div class="input-group">
                    <label>Порядок отображения</label>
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
        showToast('Ошибка загрузки урока', 'error');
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
        
        showToast('✅ Урок обновлён!', 'success');
        closeModal();
        manageCourse(currentCourseId);
    } catch (error) {
        showToast('❌ Ошибка обновления урока', 'error');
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
        
        showToast('🗑️ Урок удалён', 'success');
        manageCourse(currentCourseId);
    } catch (error) {
        showToast('❌ Ошибка удаления урока', 'error');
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
                <div style="display: flex; justify-content: space-between; align-items: center; margin: 1.5rem 0 1rem 0;">
                    <h4>📝 Задания</h4>
                    <button class="btn btn-primary btn-sm" onclick="showCreateAssignmentForm('${lessonId}')">+ Добавить задание</button>
                </div>
                <div id="assignmentsList">
        `;
        
        if (assignments.length === 0) {
            content += '<div style="text-align: center; padding: 2rem; color: #999;">Нет заданий. Создайте первое задание!</div>';
        } else {
            for (const assignment of assignments) {
                content += `
                    <div style="background: white; border: 1px solid #e0e0e0; border-radius: 12px; padding: 1rem; margin-bottom: 1rem;">
                        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 0.5rem;">
                            <strong style="font-size: 1.1rem;">📝 ${escapeHtml(assignment.title)}</strong>
                            <div>
                                <button class="btn btn-sm btn-outline" onclick="editAssignment('${assignment.id}')">✏️</button>
                                <button class="btn btn-sm btn-danger" onclick="deleteAssignment('${assignment.id}')">🗑️</button>
                            </div>
                        </div>
                        <p style="color: #666; margin-bottom: 0.5rem;">${escapeHtml(assignment.description)}</p>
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
        showToast('Ошибка загрузки заданий', 'error');
    }
}

async function showCreateAssignmentForm(lessonId) {
    const content = `
        <h3>➕ Создание задания</h3>
        <form onsubmit="createAssignment(event, '${lessonId}')">
            <div class="input-group">
                <label>Название задания</label>
                <input type="text" id="assignmentTitle" placeholder="Например: Функция удвоения числа" required>
            </div>
            <div class="input-group">
                <label>Описание задания</label>
                <textarea id="assignmentDescription" rows="3" placeholder="Что нужно сделать..." required></textarea>
            </div>
            <div class="input-group">
                <label>Язык программирования</label>
                <select id="assignmentLanguage">
                    <option value="python">🐍 Python</option>
                    <option value="javascript">📜 JavaScript</option>
                    <option value="java">☕ Java</option>
                    <option value="go">🐹 Go</option>
                </select>
            </div>
            <div class="input-group">
                <label>Тесты (JSON формат)</label>
                <textarea id="assignmentTests" rows="5" required>[
    {"input": "5", "expected": "10", "weight": 1},
    {"input": "10", "expected": "20", "weight": 1}
]</textarea>
                <small style="color: #666;">Формат: массив объектов с полями input (входные данные), expected (ожидаемый результат), weight (вес теста)</small>
            </div>
            <div class="input-group">
                <label>Максимальный балл</label>
                <input type="number" id="assignmentMaxScore" value="100">
            </div>
            <div class="input-group">
                <label>Лимит времени (секунд)</label>
                <input type="number" id="assignmentTimeLimit" value="5">
            </div>
            <div class="input-group">
                <label>Лимит памяти (MB)</label>
                <input type="number" id="assignmentMemoryLimit" value="256">
            </div>
            <div class="form-actions">
                <button type="submit" class="btn btn-primary">Создать задание</button>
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
        
        showToast('✅ Задание создано!', 'success');
        closeModal();
        manageAssignments(lessonId);
    } catch (error) {
        showToast('❌ Ошибка создания задания', 'error');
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
                <div class="input-group">
                    <label>Название задания</label>
                    <input type="text" id="assignmentTitle" value="${escapeHtml(assignment.title)}" required>
                </div>
                <div class="input-group">
                    <label>Описание задания</label>
                    <textarea id="assignmentDescription" rows="3" required>${escapeHtml(assignment.description)}</textarea>
                </div>
                <div class="input-group">
                    <label>Язык программирования</label>
                    <select id="assignmentLanguage">
                        <option value="python" ${assignment.language === 'python' ? 'selected' : ''}>🐍 Python</option>
                        <option value="javascript" ${assignment.language === 'javascript' ? 'selected' : ''}>📜 JavaScript</option>
                        <option value="java" ${assignment.language === 'java' ? 'selected' : ''}>☕ Java</option>
                        <option value="go" ${assignment.language === 'go' ? 'selected' : ''}>🐹 Go</option>
                    </select>
                </div>
                <div class="input-group">
                    <label>Тесты (JSON формат)</label>
                    <textarea id="assignmentTests" rows="5" required>${assignment.tests_json}</textarea>
                </div>
                <div class="input-group">
                    <label>Максимальный балл</label>
                    <input type="number" id="assignmentMaxScore" value="${assignment.max_score}">
                </div>
                <div class="input-group">
                    <label>Лимит времени (секунд)</label>
                    <input type="number" id="assignmentTimeLimit" value="${assignment.time_limit}">
                </div>
                <div class="input-group">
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
        showToast('Ошибка загрузки задания', 'error');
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
        
        showToast('✅ Задание обновлено!', 'success');
        closeModal();
        
        const lessonResponse = await fetch(`${API_BASE_URL}/assignments/${assignmentId}`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        const updated = await lessonResponse.json();
        manageAssignments(updated.lesson_id);
    } catch (error) {
        showToast('❌ Ошибка обновления задания', 'error');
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
        
        showToast('🗑️ Задание удалено', 'success');
        closeModal();
    } catch (error) {
        showToast('❌ Ошибка удаления задания', 'error');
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
        showToast('Ошибка загрузки курсов', 'error');
    }
}

function displayStudentCourses(courses) {
    const container = document.getElementById('studentCoursesGrid');
    
    if (courses.length === 0) {
        container.innerHTML = `
            <div class="empty-state" style="text-align: center; padding: 3rem;">
                <div style="font-size: 4rem; margin-bottom: 1rem;">📭</div>
                <h3>Вы пока не записаны ни на один курс</h3>
                <p style="color: #666; margin-bottom: 1.5rem;">Получите код курса у преподавателя и присоединяйтесь!</p>
                <button class="btn btn-primary" onclick="showJoinCourseForm()">🔑 Присоединиться к курсу</button>
            </div>
        `;
        return;
    }
    
    container.innerHTML = courses.map(course => `
        <div class="course-card" onclick="viewCourse('${course.id}')">
            <h3>${escapeHtml(course.title)}</h3>
            <p>${escapeHtml(course.description || 'Нет описания')}</p>
            <div class="course-meta">
                <span>👨‍🏫 ${escapeHtml(course.teacher?.full_name || 'Unknown')}</span>
                <span>📚 Начать обучение →</span>
            </div>
        </div>
    `).join('');
}

function showJoinCourseForm() {
    document.getElementById('joinCoursePanel').style.display = 'block';
}

function hideJoinCourseForm() {
    document.getElementById('joinCoursePanel').style.display = 'none';
    document.getElementById('courseCode').value = '';
}

async function joinCourse(event) {
    event.preventDefault();
    
    const code = document.getElementById('courseCode').value;
    
    try {
        const response = await fetch(`${API_BASE_URL}/student/courses/${code}/join`, {
            method: 'POST',
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.error || 'Failed to join course');
        }
        
        showToast('✅ Вы успешно присоединились к курсу!', 'success');
        hideJoinCourseForm();
        loadStudentCourses();
    } catch (error) {
        showToast(error.message, 'error');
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
            <div>
                <h3 style="margin-bottom: 0.5rem;">📚 ${escapeHtml(course.title)}</h3>
                <p style="color: #666; margin-bottom: 1.5rem;">${escapeHtml(course.description || 'Нет описания')}</p>
                <div class="modules-list">
        `;
        
        for (const module of modules) {
            content += `
                <div style="background: #f8f9fa; border-radius: 12px; padding: 1rem; margin-bottom: 1rem;">
                    <h4 style="margin-bottom: 0.5rem;">📦 ${escapeHtml(module.title)}</h4>
                    <p style="color: #666; margin-bottom: 1rem;">${escapeHtml(module.description || '')}</p>
                    <div class="lessons-list">
            `;
            
            const lessonsResponse = await fetch(`${API_BASE_URL}/modules/${module.id}/lessons`, {
                headers: { 'Authorization': `Bearer ${currentToken}` }
            });
            
            if (lessonsResponse.ok) {
                const lessons = await lessonsResponse.json();
                for (const lesson of lessons) {
                    content += `
                        <div style="background: white; padding: 0.75rem; margin: 0.5rem 0; border-radius: 8px; cursor: pointer;" onclick="viewLesson('${lesson.id}')">
                            📖 ${escapeHtml(lesson.title)}
                        </div>
                    `;
                }
            }
            
            content += `</div></div>`;
        }
        
        if (modules.length === 0) {
            content += '<div style="text-align: center; padding: 2rem; color: #999;">В этом курсе пока нет модулей</div>';
        }
        
        content += `</div></div>`;
        
        document.getElementById('modalTitle').textContent = course.title;
        document.getElementById('modalBody').innerHTML = content;
        document.getElementById('courseModal').style.display = 'flex';
        
    } catch (error) {
        showToast('Ошибка загрузки курса', 'error');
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
            <div>
                <h3 style="margin-bottom: 0.5rem;">📖 ${escapeHtml(lesson.title)}</h3>
                <div style="background: #f8f9fa; padding: 1rem; border-radius: 12px; margin-bottom: 1.5rem;">
                    <p>${escapeHtml(lesson.content_text || 'Нет содержания')}</p>
                </div>
                <h4 style="margin-bottom: 1rem;">📝 Задания к уроку</h4>
                <div class="assignments-list">
        `;
        
        for (const assignment of assignments) {
            content += `
                <div style="background: white; border: 1px solid #e0e0e0; border-radius: 12px; padding: 1rem; margin-bottom: 1rem;">
                    <h4 style="margin-bottom: 0.5rem;">${escapeHtml(assignment.title)}</h4>
                    <p style="color: #666; margin-bottom: 0.5rem;">${escapeHtml(assignment.description)}</p>
                    <p style="margin-bottom: 1rem;"><strong>Язык:</strong> ${assignment.language} | <strong>Макс. балл:</strong> ${assignment.max_score}</p>
                    <button class="btn btn-primary" onclick="openCodingInterface('${assignment.id}')">💻 Решать задание</button>
                </div>
            `;
        }
        
        if (assignments.length === 0) {
            content += '<div style="text-align: center; padding: 2rem; color: #999;">В этом уроке пока нет заданий</div>';
        }
        
        content += `</div></div>`;
        
        document.getElementById('modalTitle').textContent = lesson.title;
        document.getElementById('modalBody').innerHTML = content;
        document.getElementById('courseModal').style.display = 'flex';
        
    } catch (error) {
        showToast('Ошибка загрузки урока', 'error');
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
        
        const submissionsResponse = await fetch(`${API_BASE_URL}/assignments/${assignmentId}/submissions/my`, {
            headers: { 'Authorization': `Bearer ${currentToken}` }
        });
        
        const submissions = submissionsResponse.ok ? await submissionsResponse.json() : [];
        
        const starterCode = getStarterCode(assignment.language);
        
        const content = `
            <div class="coding-interface">
                <div class="coding-sidebar">
                    <div style="margin-bottom: 1.5rem;">
                        <h3>📝 ${escapeHtml(assignment.title)}</h3>
                        <p style="color: #666; margin-top: 0.5rem;">${escapeHtml(assignment.description)}</p>
                    </div>
                    <div style="margin-bottom: 1.5rem;">
                        <h4>⚙️ Параметры</h4>
                        <p><strong>Язык:</strong> ${assignment.language}</p>
                        <p><strong>Лимит времени:</strong> ${assignment.time_limit} сек</p>
                        <p><strong>Лимит памяти:</strong> ${assignment.memory_limit} MB</p>
                        <p><strong>Макс. балл:</strong> ${assignment.max_score}</p>
                    </div>
                    <div>
                        <h4>🧪 Тесты</h4>
                        <pre id="testCasesPreview" style="background: white; padding: 0.75rem; border-radius: 8px; font-size: 0.875rem;">Загрузка...</pre>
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
        document.getElementById('codingBody').innerHTML = content;
        document.getElementById('codingModal').style.display = 'flex';
        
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
        
        loadTestCasesPreview(assignment.tests_json);
        loadSubmissionsList(assignmentId, submissions);
        
    } catch (error) {
        showToast('Ошибка загрузки задания', 'error');
    }
}

function getStarterCode(language) {
    const starters = {
        python: `def solve(input_data):
    """
    Напишите ваше решение здесь.
    input_data - входные данные (строка)
    Верните результат в виде строки
    """
    # Пример: удвоение числа
    return str(int(input_data) * 2)`,
        
        javascript: `function solve(input) {
    /**
     * Напишите ваше решение здесь.
     * input - входные данные (строка)
     * Верните результат в виде строки
     */
    // Пример: удвоение числа
    return String(parseInt(input) * 2);
}`,
        
        java: `public class Solution {
    /**
     * Напишите ваше решение здесь.
     * input - входные данные (строка)
     * Верните результат в виде строки
     */
    public static String solve(String input) {
        // Пример: удвоение числа
        return String.valueOf(Integer.parseInt(input) * 2);
    }
}`,
        
        go: `package main

func solve(input string) string {
    // Напишите ваше решение здесь.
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
                `📌 Тест ${i + 1}:\n   Вход: ${JSON.stringify(test.input)}\n   Ожидаемый вывод: ${JSON.stringify(test.expected)}\n`
            ).join('\n');
        } else {
            preview.innerHTML = 'Нет тестов для отображения';
        }
    } catch (error) {
        document.getElementById('testCasesPreview').innerHTML = 'Ошибка загрузки тестов';
    }
}

function loadSubmissionsList(assignmentId, submissions) {
    const container = document.getElementById('submissionsList');
    
    if (!submissions || submissions.length === 0) {
        container.innerHTML = '<h4>📋 Мои решения</h4><div style="text-align: center; padding: 1rem; color: #999;">У вас пока нет решений</div>';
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
            ${sub.result_json ? `<details><summary>📊 Детали тестов</summary><pre style="background: #1e1e1e; color: #d4d4d4; padding: 0.5rem; border-radius: 4px; margin-top: 0.5rem; overflow-x: auto;">${JSON.stringify(JSON.parse(sub.result_json), null, 2)}</pre></details>` : ''}
        </div>
    `).join('');
}

async function runTestsFromCoding(assignmentId) {
    const code = codeEditor.getValue();
    const resultsDiv = document.getElementById('testResults');
    
    if (!code.trim()) {
        showToast('Введите код для тестирования', 'error');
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
                    <div class="test-summary" style="padding: 0.75rem; background: white; border-radius: 8px; margin-bottom: 1rem;">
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
            showToast(`✅ Тесты завершены. Результат: ${result.passed_tests}/${result.total_tests}`, 'success');
        } else {
            resultsDiv.innerHTML = `
                <div class="results-panel" style="background: #ffebee;">
                    <h4>❌ Ошибка выполнения</h4>
                    <pre style="background: white; padding: 0.5rem; border-radius: 4px; overflow-x: auto;">${result.output || result.errors?.join('\n')}</pre>
                </div>
            `;
            showToast('❌ Ошибка выполнения кода', 'error');
        }
    } catch (error) {
        resultsDiv.innerHTML = `
            <div class="results-panel" style="background: #ffebee;">
                <h4>❌ Ошибка</h4>
                <p>${error.message}</p>
            </div>
        `;
        showToast(error.message, 'error');
    }
}

async function submitSolutionFromCoding(assignmentId) {
    const code = codeEditor.getValue();
    
    if (!code.trim()) {
        showToast('Введите код для отправки', 'error');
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
        showToast(`✅ Решение отправлено! ID: ${submission.id}`, 'success');
        
        setTimeout(() => {
            refreshSubmissions(assignmentId);
        }, 3000);
        
    } catch (error) {
        showToast('❌ Ошибка отправки решения', 'error');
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
            
            const completed = submissions.find(s => s.status === 'completed');
            if (completed) {
                showToast(`🎉 Решение проверено! Оценка: ${completed.score}`, 'success');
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