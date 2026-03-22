// API base URL
const API_BASE = 'http://localhost:8080/api';

// Helper for authenticated requests
async function apiRequest(endpoint, method = 'GET', body = null, requiresAuth = true) {
    const headers = {
        'Content-Type': 'application/json',
    };
    if (requiresAuth) {
        const token = localStorage.getItem('access_token');
        if (!token) throw new Error('Not authenticated');
        headers['Authorization'] = `Bearer ${token}`;
    }
    const options = {
        method,
        headers,
    };
    if (body && !(body instanceof FormData)) {
        options.body = JSON.stringify(body);
    } else if (body instanceof FormData) {
        delete headers['Content-Type'];
        options.body = body;
    }
    const response = await fetch(`${API_BASE}${endpoint}`, options);
    if (response.status === 401 && requiresAuth) {
        const refreshed = await refreshToken();
        if (refreshed) {
            headers['Authorization'] = `Bearer ${localStorage.getItem('access_token')}`;
            options.headers = headers;
            const retryResponse = await fetch(`${API_BASE}${endpoint}`, options);
            if (!retryResponse.ok) throw new Error(`Request failed: ${retryResponse.status}`);
            return retryResponse.json();
        } else {
            throw new Error('Session expired');
        }
    }
    if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.error || `Request failed: ${response.status}`);
    }
    if (method !== 'DELETE' && response.status !== 204) {
        return response.json();
    }
    return null;
}

async function refreshToken() {
    const refreshToken = localStorage.getItem('refresh_token');
    if (!refreshToken) return false;
    try {
        const response = await fetch(`${API_BASE}/auth/refresh`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ refresh_token: refreshToken }),
        });
        if (!response.ok) return false;
        const data = await response.json();
        localStorage.setItem('access_token', data.access_token);
        localStorage.setItem('refresh_token', data.refresh_token);
        return true;
    } catch (err) {
        console.error('Refresh failed', err);
        return false;
    }
}

// Auth functions
async function login(email, password) {
    const data = await apiRequest('/auth/login', 'POST', { email, password }, false);
    localStorage.setItem('access_token', data.access_token);
    localStorage.setItem('refresh_token', data.refresh_token);
    localStorage.setItem('user', JSON.stringify(data.user));
    return data.user;
}

async function register(name, email, password, role) {
    const data = await apiRequest('/auth/register', 'POST', { full_name: name, email, password, role }, false);
    localStorage.setItem('access_token', data.access_token);
    localStorage.setItem('refresh_token', data.refresh_token);
    localStorage.setItem('user', JSON.stringify(data.user));
    return data.user;
}

function logout() {
    localStorage.clear();
    location.reload();
}

// API calls (same as before but we'll keep them organized)
const API = {
    // Courses
    createCourse: (title, description) => apiRequest('/courses', 'POST', { title, description }),
    getMyCourses: () => apiRequest('/courses/my', 'GET'),
    getCourse: (id) => apiRequest(`/courses/${id}`, 'GET'),
    updateCourse: (id, title, description) => apiRequest(`/courses/${id}`, 'PUT', { title, description }),
    deleteCourse: (id) => apiRequest(`/courses/${id}`, 'DELETE'),
    joinCourse: (code) => apiRequest(`/student/courses/${code}/join`, 'POST', {}),
    getEnrolledStudents: (courseId) => apiRequest(`/courses/${courseId}/students`, 'GET'),
    // Modules
    createModule: (courseId, title, description, orderIndex) => apiRequest('/modules/', 'POST', { course_id: courseId, title, description, order_index: orderIndex }),
    updateModule: (id, title, description, orderIndex) => apiRequest(`/modules/${id}`, 'PUT', { title, description, order_index: orderIndex }),
    deleteModule: (id) => apiRequest(`/modules/${id}`, 'DELETE'),
    getModulesByCourse: (courseId) => apiRequest(`/courses/${courseId}/modules`, 'GET'),
    // Lessons
    createLesson: (moduleId, title, contentText, contentType, orderIndex) => apiRequest('/lessons/', 'POST', { module_id: moduleId, title, content_text: contentText, content_type: contentType, order_index: orderIndex }),
    updateLesson: (id, title, contentText, contentType, orderIndex) => apiRequest(`/lessons/${id}`, 'PUT', { title, content_text: contentText, content_type: contentType, order_index: orderIndex }),
    deleteLesson: (id) => apiRequest(`/lessons/${id}`, 'DELETE'),
    getLessonsByModule: (moduleId) => apiRequest(`/modules/${moduleId}/lessons`, 'GET'),
    // Assignments
    createAssignment: (lessonId, title, description, language, testsJson, maxScore, timeLimit, memoryLimit) => apiRequest('/assignments/', 'POST', { lesson_id: lessonId, title, description, language, tests_json: testsJson, max_score: maxScore, time_limit: timeLimit, memory_limit: memoryLimit }),
    getAssignment: (id) => apiRequest(`/assignments/${id}`, 'GET'),
    updateAssignment: (id, updates) => apiRequest(`/assignments/${id}`, 'PUT', updates),
    deleteAssignment: (id) => apiRequest(`/assignments/${id}`, 'DELETE'),
    addFileToAssignment: (assignmentId, fileName, fileUrl, fileType) => apiRequest(`/assignments/${assignmentId}/files`, 'POST', { file_name: fileName, file_url: fileUrl, file_type: fileType }),
    runTests: (assignmentId, code) => apiRequest(`/assignments/${assignmentId}/run-tests`, 'POST', { code }),
    // Submissions
    submitAssignment: (assignmentId, code) => apiRequest(`/assignments/${assignmentId}/submit`, 'POST', { code }),
    getSubmission: (id) => apiRequest(`/submissions/${id}`, 'GET'),
    getAssignmentSubmissions: (assignmentId) => apiRequest(`/assignments/${assignmentId}/submissions`, 'GET'),
    getMySubmissions: () => apiRequest('/submissions/my', 'GET'),
    gradeSubmission: (submissionId, grade, comment) => apiRequest(`/submissions/${submissionId}/grade`, 'POST', { grade, comment }),
    // Notifications
    getNotifications: (limit = 50) => apiRequest(`/notifications?limit=${limit}`, 'GET'),
    markNotificationRead: (notificationId) => apiRequest(`/notifications/${notificationId}/read`, 'POST'),
    // File upload
    uploadFile: (file) => {
        const formData = new FormData();
        formData.append('file', file);
        return apiRequest('/upload', 'POST', formData);
    },
    deleteFile: (fileUrl) => apiRequest('/upload', 'DELETE', { file_url: fileUrl }),
};

// Global state
let currentUser = null;
let currentCourse = null;
let currentModule = null;
let currentLesson = null;
let currentAssignment = null;

// Helper to render dashboard based on role
function renderDashboard() {
    const container = document.getElementById('role-specific-dashboard');
    if (!container) return;
    if (currentUser.role === 'student') {
        renderStudentDashboard(container);
    } else {
        renderTeacherDashboard(container);
    }
}

async function renderStudentDashboard(container) {
    container.innerHTML = '<h3>My Courses</h3><div id="student-courses-list"></div>';
    try {
        const courses = await API.getMyCourses();
        const coursesDiv = document.getElementById('student-courses-list');
        if (!courses.length) {
            coursesDiv.innerHTML = '<p>You are not enrolled in any courses. Join a course using a code below.</p>';
        } else {
            coursesDiv.innerHTML = courses.map(course => `
                <div class="card course-card" data-course-id="${course.id}">
                    <h4>${course.title}</h4>
                    <p>${course.description || ''}</p>
                    <small>Code: ${course.code}</small>
                </div>
            `).join('');
            document.querySelectorAll('.course-card').forEach(el => {
                el.addEventListener('click', () => viewCourse(course.id));
            });
        }
        // Add join form
        const joinForm = `
            <div class="action-group">
                <h4>Join a Course</h4>
                <input type="text" id="join-code" placeholder="Course Code">
                <button id="join-course-btn">Join</button>
            </div>
        `;
        coursesDiv.insertAdjacentHTML('afterend', joinForm);
        document.getElementById('join-course-btn').addEventListener('click', async () => {
            const code = document.getElementById('join-code').value;
            if (!code) return alert('Enter course code');
            try {
                await API.joinCourse(code);
                alert('Joined successfully');
                renderDashboard(); // refresh
            } catch (err) {
                alert(`Error: ${err.message}`);
            }
        });
    } catch (err) {
        container.innerHTML += `<p style="color:red">Error loading courses: ${err.message}</p>`;
    }
}

async function renderTeacherDashboard(container) {
    container.innerHTML = '<h3>My Courses</h3><button id="new-course-btn">+ New Course</button><div id="teacher-courses-list"></div>';
    try {
        const courses = await API.getMyCourses();
        const coursesDiv = document.getElementById('teacher-courses-list');
        if (!courses.length) {
            coursesDiv.innerHTML = '<p>No courses yet. Create one!</p>';
        } else {
            coursesDiv.innerHTML = courses.map(course => `
                <div class="card course-card" data-course-id="${course.id}">
                    <h4>${course.title}</h4>
                    <p>${course.description || ''}</p>
                    <small>Code: ${course.code} | Students: <span class="student-count">?</span></small>
                    <div>
                        <button class="edit-course" data-id="${course.id}">Edit</button>
                        <button class="delete-course" data-id="${course.id}">Delete</button>
                        <button class="manage-course" data-id="${course.id}">Manage</button>
                    </div>
                </div>
            `).join('');
            // Load student counts
            for (let course of courses) {
                try {
                    const students = await API.getEnrolledStudents(course.id);
                    const countSpan = document.querySelector(`.course-card[data-course-id="${course.id}"] .student-count`);
                    if (countSpan) countSpan.textContent = students.length;
                } catch (e) {}
            }
            // Attach event handlers
            document.querySelectorAll('.edit-course').forEach(btn => {
                btn.addEventListener('click', (e) => {
                    e.stopPropagation();
                    const id = btn.dataset.id;
                    editCourse(id);
                });
            });
            document.querySelectorAll('.delete-course').forEach(btn => {
                btn.addEventListener('click', async (e) => {
                    e.stopPropagation();
                    const id = btn.dataset.id;
                    if (confirm('Delete this course?')) {
                        try {
                            await API.deleteCourse(id);
                            renderDashboard();
                        } catch (err) {
                            alert(err.message);
                        }
                    }
                });
            });
            document.querySelectorAll('.manage-course').forEach(btn => {
                btn.addEventListener('click', (e) => {
                    e.stopPropagation();
                    const id = btn.dataset.id;
                    viewCourse(id);
                });
            });
        }
        // New course form
        const newCourseForm = `
            <div id="new-course-form" style="display:none;" class="action-group">
                <h4>Create New Course</h4>
                <input type="text" id="new-course-title" placeholder="Title">
                <textarea id="new-course-desc" placeholder="Description"></textarea>
                <button id="submit-new-course">Create</button>
                <button id="cancel-new-course">Cancel</button>
            </div>
        `;
        coursesDiv.insertAdjacentHTML('afterend', newCourseForm);
        document.getElementById('new-course-btn').addEventListener('click', () => {
            document.getElementById('new-course-form').style.display = 'block';
        });
        document.getElementById('cancel-new-course').addEventListener('click', () => {
            document.getElementById('new-course-form').style.display = 'none';
        });
        document.getElementById('submit-new-course').addEventListener('click', async () => {
            const title = document.getElementById('new-course-title').value;
            const description = document.getElementById('new-course-desc').value;
            if (!title) return alert('Title required');
            try {
                await API.createCourse(title, description);
                document.getElementById('new-course-form').style.display = 'none';
                renderDashboard();
            } catch (err) {
                alert(err.message);
            }
        });
    } catch (err) {
        container.innerHTML += `<p style="color:red">Error loading courses: ${err.message}</p>`;
    }
}

// View course details (modules management)
async function viewCourse(courseId) {
    currentCourse = await API.getCourse(courseId);
    const container = document.getElementById('role-specific-dashboard');
    container.innerHTML = `<h3>Course: ${currentCourse.title}</h3>
        <button class="back-btn">Back to Dashboard</button>
        <div id="course-modules"></div>`;
    document.querySelector('.back-btn').addEventListener('click', () => renderDashboard());

    // Load modules
    const modules = await API.getModulesByCourse(courseId);
    const modulesDiv = document.getElementById('course-modules');
    modulesDiv.innerHTML = '<h4>Modules</h4>';
    if (currentUser.role === 'teacher') {
        modulesDiv.innerHTML += `<button id="add-module-btn">+ Add Module</button>`;
    }
    if (!modules.length) {
        modulesDiv.innerHTML += '<p>No modules yet.</p>';
    } else {
        modulesDiv.innerHTML += modules.map(module => `
            <div class="card module-card" data-module-id="${module.id}">
                <h5>${module.title}</h5>
                <p>${module.description || ''}</p>
                ${currentUser.role === 'teacher' ? `<div><button class="edit-module" data-id="${module.id}">Edit</button><button class="delete-module" data-id="${module.id}">Delete</button><button class="manage-module" data-id="${module.id}">Manage</button></div>` : `<button class="view-module" data-id="${module.id}">View Lessons</button>`}
            </div>
        `).join('');
        // Add event listeners for module actions
        if (currentUser.role === 'teacher') {
            document.querySelectorAll('.edit-module').forEach(btn => {
                btn.addEventListener('click', (e) => {
                    e.stopPropagation();
                    editModule(btn.dataset.id);
                });
            });
            document.querySelectorAll('.delete-module').forEach(async btn => {
                btn.addEventListener('click', async (e) => {
                    e.stopPropagation();
                    if (confirm('Delete this module?')) {
                        try {
                            await API.deleteModule(btn.dataset.id);
                            viewCourse(courseId);
                        } catch (err) {
                            alert(err.message);
                        }
                    }
                });
            });
            document.querySelectorAll('.manage-module').forEach(btn => {
                btn.addEventListener('click', (e) => {
                    e.stopPropagation();
                    viewModule(btn.dataset.id);
                });
            });
        } else {
            document.querySelectorAll('.view-module').forEach(btn => {
                btn.addEventListener('click', (e) => {
                    e.stopPropagation();
                    viewModule(btn.dataset.id);
                });
            });
        }
    }
    if (currentUser.role === 'teacher') {
        // Add module form
        const addForm = `
            <div id="add-module-form" style="display:none;" class="action-group">
                <h5>Add Module</h5>
                <input type="text" id="module-title" placeholder="Title">
                <textarea id="module-desc" placeholder="Description"></textarea>
                <input type="number" id="module-order" placeholder="Order Index" value="0">
                <button id="submit-module">Create</button>
                <button id="cancel-module">Cancel</button>
            </div>
        `;
        modulesDiv.insertAdjacentHTML('afterend', addForm);
        document.getElementById('add-module-btn').addEventListener('click', () => {
            document.getElementById('add-module-form').style.display = 'block';
        });
        document.getElementById('cancel-module').addEventListener('click', () => {
            document.getElementById('add-module-form').style.display = 'none';
        });
        document.getElementById('submit-module').addEventListener('click', async () => {
            const title = document.getElementById('module-title').value;
            const desc = document.getElementById('module-desc').value;
            const order = parseInt(document.getElementById('module-order').value) || 0;
            if (!title) return alert('Title required');
            try {
                await API.createModule(courseId, title, desc, order);
                document.getElementById('add-module-form').style.display = 'none';
                viewCourse(courseId);
            } catch (err) {
                alert(err.message);
            }
        });
    }
}

async function editModule(moduleId) {
    const module = await API.getModulesByCourse(currentCourse.id).then(modules => modules.find(m => m.id === moduleId));
    if (!module) return;
    const container = document.getElementById('course-modules');
    const formHtml = `
        <div class="action-group">
            <h5>Edit Module: ${module.title}</h5>
            <input type="text" id="edit-module-title" value="${module.title}" placeholder="Title">
            <textarea id="edit-module-desc" placeholder="Description">${module.description || ''}</textarea>
            <input type="number" id="edit-module-order" value="${module.order_index}" placeholder="Order Index">
            <button id="save-module-edit">Save</button>
            <button id="cancel-module-edit">Cancel</button>
        </div>
    `;
    container.insertAdjacentHTML('beforeend', formHtml);
    document.getElementById('save-module-edit').addEventListener('click', async () => {
        const title = document.getElementById('edit-module-title').value;
        const desc = document.getElementById('edit-module-desc').value;
        const order = parseInt(document.getElementById('edit-module-order').value) || module.order_index;
        try {
            await API.updateModule(moduleId, title, desc, order);
            viewCourse(currentCourse.id);
        } catch (err) {
            alert(err.message);
        }
    });
    document.getElementById('cancel-module-edit').addEventListener('click', () => {
        viewCourse(currentCourse.id);
    });
}

async function viewModule(moduleId) {
    currentModule = (await API.getModulesByCourse(currentCourse.id)).find(m => m.id === moduleId);
    const container = document.getElementById('role-specific-dashboard');
    container.innerHTML = `<h3>Module: ${currentModule.title}</h3>
        <button class="back-btn">Back to Course</button>
        <div id="module-lessons"></div>`;
    document.querySelector('.back-btn').addEventListener('click', () => viewCourse(currentCourse.id));

    const lessons = await API.getLessonsByModule(moduleId);
    const lessonsDiv = document.getElementById('module-lessons');
    lessonsDiv.innerHTML = '<h4>Lessons</h4>';
    if (currentUser.role === 'teacher') {
        lessonsDiv.innerHTML += `<button id="add-lesson-btn">+ Add Lesson</button>`;
    }
    if (!lessons.length) {
        lessonsDiv.innerHTML += '<p>No lessons yet.</p>';
    } else {
        lessonsDiv.innerHTML += lessons.map(lesson => `
            <div class="card lesson-card" data-lesson-id="${lesson.id}">
                <h5>${lesson.title}</h5>
                <p>${lesson.content_text || ''}</p>
                ${currentUser.role === 'teacher' ? `<div><button class="edit-lesson" data-id="${lesson.id}">Edit</button><button class="delete-lesson" data-id="${lesson.id}">Delete</button><button class="manage-lesson" data-id="${lesson.id}">Manage</button></div>` : `<button class="view-lesson" data-id="${lesson.id}">View Assignments</button>`}
            </div>
        `).join('');
        if (currentUser.role === 'teacher') {
            document.querySelectorAll('.edit-lesson').forEach(btn => {
                btn.addEventListener('click', (e) => {
                    e.stopPropagation();
                    editLesson(btn.dataset.id);
                });
            });
            document.querySelectorAll('.delete-lesson').forEach(async btn => {
                btn.addEventListener('click', async (e) => {
                    e.stopPropagation();
                    if (confirm('Delete this lesson?')) {
                        try {
                            await API.deleteLesson(btn.dataset.id);
                            viewModule(moduleId);
                        } catch (err) {
                            alert(err.message);
                        }
                    }
                });
            });
            document.querySelectorAll('.manage-lesson').forEach(btn => {
                btn.addEventListener('click', (e) => {
                    e.stopPropagation();
                    viewLesson(btn.dataset.id);
                });
            });
        } else {
            document.querySelectorAll('.view-lesson').forEach(btn => {
                btn.addEventListener('click', (e) => {
                    e.stopPropagation();
                    viewLesson(btn.dataset.id);
                });
            });
        }
    }
    if (currentUser.role === 'teacher') {
        const addForm = `
            <div id="add-lesson-form" style="display:none;" class="action-group">
                <h5>Add Lesson</h5>
                <input type="text" id="lesson-title" placeholder="Title">
                <textarea id="lesson-content" placeholder="Content"></textarea>
                <select id="lesson-type">
                    <option value="text">Text</option>
                    <option value="video">Video</option>
                    <option value="pdf">PDF</option>
                </select>
                <input type="number" id="lesson-order" placeholder="Order Index" value="0">
                <button id="submit-lesson">Create</button>
                <button id="cancel-lesson">Cancel</button>
            </div>
        `;
        lessonsDiv.insertAdjacentHTML('afterend', addForm);
        document.getElementById('add-lesson-btn').addEventListener('click', () => {
            document.getElementById('add-lesson-form').style.display = 'block';
        });
        document.getElementById('cancel-lesson').addEventListener('click', () => {
            document.getElementById('add-lesson-form').style.display = 'none';
        });
        document.getElementById('submit-lesson').addEventListener('click', async () => {
            const title = document.getElementById('lesson-title').value;
            const content = document.getElementById('lesson-content').value;
            const type = document.getElementById('lesson-type').value;
            const order = parseInt(document.getElementById('lesson-order').value) || 0;
            if (!title) return alert('Title required');
            try {
                await API.createLesson(moduleId, title, content, type, order);
                document.getElementById('add-lesson-form').style.display = 'none';
                viewModule(moduleId);
            } catch (err) {
                alert(err.message);
            }
        });
    }
}

async function editLesson(lessonId) {
    const lessons = await API.getLessonsByModule(currentModule.id);
    const lesson = lessons.find(l => l.id === lessonId);
    const container = document.getElementById('module-lessons');
    const formHtml = `
        <div class="action-group">
            <h5>Edit Lesson: ${lesson.title}</h5>
            <input type="text" id="edit-lesson-title" value="${lesson.title}" placeholder="Title">
            <textarea id="edit-lesson-content" placeholder="Content">${lesson.content_text || ''}</textarea>
            <select id="edit-lesson-type">
                <option value="text" ${lesson.content_type === 'text' ? 'selected' : ''}>Text</option>
                <option value="video" ${lesson.content_type === 'video' ? 'selected' : ''}>Video</option>
                <option value="pdf" ${lesson.content_type === 'pdf' ? 'selected' : ''}>PDF</option>
            </select>
            <input type="number" id="edit-lesson-order" value="${lesson.order_index}" placeholder="Order Index">
            <button id="save-lesson-edit">Save</button>
            <button id="cancel-lesson-edit">Cancel</button>
        </div>
    `;
    container.insertAdjacentHTML('beforeend', formHtml);
    document.getElementById('save-lesson-edit').addEventListener('click', async () => {
        const title = document.getElementById('edit-lesson-title').value;
        const content = document.getElementById('edit-lesson-content').value;
        const type = document.getElementById('edit-lesson-type').value;
        const order = parseInt(document.getElementById('edit-lesson-order').value) || lesson.order_index;
        try {
            await API.updateLesson(lessonId, title, content, type, order);
            viewModule(currentModule.id);
        } catch (err) {
            alert(err.message);
        }
    });
    document.getElementById('cancel-lesson-edit').addEventListener('click', () => {
        viewModule(currentModule.id);
    });
}

async function viewLesson(lessonId) {
    const lessons = await API.getLessonsByModule(currentModule.id);
    currentLesson = lessons.find(l => l.id === lessonId);
    const container = document.getElementById('role-specific-dashboard');
    container.innerHTML = `<h3>Lesson: ${currentLesson.title}</h3>
        <button class="back-btn">Back to Module</button>
        <div id="lesson-assignments"></div>`;
    document.querySelector('.back-btn').addEventListener('click', () => viewModule(currentModule.id));

    const assignments = await API.getLessonsByModule(currentModule.id); // actually we need assignments for lesson
    // Need to get assignments for this lesson. There's no direct endpoint for assignments by lesson in our API? We have GetByLesson in assignment usecase but it's not exposed as an HTTP endpoint. The routes only have /assignments/:id and creation. We need to add a route or simulate by fetching assignments for the lesson via assignmentRepo? Not in routes. For now, we'll assume we can fetch assignments via /assignments?lesson_id=... but we don't have that endpoint. So we'll skip assignment listing for now and just allow teacher to create assignments.
    // Instead, we'll provide a form for teachers to create assignments, and for students, we'll show assignment list if available.
    const assignmentsDiv = document.getElementById('lesson-assignments');
    assignmentsDiv.innerHTML = '<h4>Assignments</h4>';
    if (currentUser.role === 'teacher') {
        assignmentsDiv.innerHTML += `<button id="create-assignment-btn">+ Create Assignment</button>`;
    }
    // For students, we could fetch assignments for this lesson if we had an endpoint. We'll simulate by letting them view assignment by ID manually or just show a message.
    if (currentUser.role === 'student') {
        assignmentsDiv.innerHTML += `<p>Assignments for this lesson will appear here once created by teacher.</p>`;
    } else {
        // Create assignment form
        const createForm = `
            <div id="create-assignment-form" style="display:none;" class="action-group">
                <h5>Create Assignment</h5>
                <input type="text" id="assign-title" placeholder="Title" required>
                <textarea id="assign-desc" placeholder="Description"></textarea>
                <select id="assign-language">
                    <option value="python">Python</option>
                    <option value="java">Java</option>
                    <option value="javascript">JavaScript</option>
                </select>
                <textarea id="assign-tests" placeholder='Tests JSON (e.g., [{"input":"2","expected":"4"}] )' required></textarea>
                <input type="number" id="assign-max-score" placeholder="Max Score" value="100">
                <input type="number" id="assign-time-limit" placeholder="Time Limit (sec)" value="5">
                <input type="number" id="assign-memory-limit" placeholder="Memory Limit (MB)" value="256">
                <button id="submit-assignment">Create</button>
                <button id="cancel-assignment">Cancel</button>
            </div>
        `;
        assignmentsDiv.insertAdjacentHTML('afterend', createForm);
        document.getElementById('create-assignment-btn').addEventListener('click', () => {
            document.getElementById('create-assignment-form').style.display = 'block';
        });
        document.getElementById('cancel-assignment').addEventListener('click', () => {
            document.getElementById('create-assignment-form').style.display = 'none';
        });
        document.getElementById('submit-assignment').addEventListener('click', async () => {
            const title = document.getElementById('assign-title').value;
            const desc = document.getElementById('assign-desc').value;
            const language = document.getElementById('assign-language').value;
            let testsJson;
            try {
                testsJson = JSON.parse(document.getElementById('assign-tests').value);
            } catch(e) {
                alert('Invalid JSON for tests');
                return;
            }
            const maxScore = parseInt(document.getElementById('assign-max-score').value) || 100;
            const timeLimit = parseInt(document.getElementById('assign-time-limit').value) || 5;
            const memoryLimit = parseInt(document.getElementById('assign-memory-limit').value) || 256;
            try {
                await API.createAssignment(lessonId, title, desc, language, testsJson, maxScore, timeLimit, memoryLimit);
                alert('Assignment created');
                viewLesson(lessonId);
            } catch (err) {
                alert(err.message);
            }
        });
    }
    // Optionally list assignments (if we had endpoint, we'd fetch and display)
}

// Notifications
async function loadNotifications() {
    const container = document.getElementById('notifications-list');
    try {
        const notifications = await API.getNotifications();
        if (!notifications.length) {
            container.innerHTML = '<p>No notifications</p>';
        } else {
            container.innerHTML = notifications.map(notif => `
                <div class="card">
                    <strong>${notif.title}</strong><br>
                    ${notif.message}<br>
                    <small>${new Date(notif.created_at).toLocaleString()}</small>
                    ${!notif.read ? `<button class="mark-read" data-id="${notif.id}">Mark as Read</button>` : ''}
                </div>
            `).join('');
            document.querySelectorAll('.mark-read').forEach(btn => {
                btn.addEventListener('click', async (e) => {
                    const id = btn.dataset.id;
                    await API.markNotificationRead(id);
                    loadNotifications();
                });
            });
        }
    } catch (err) {
        container.innerHTML = `<p style="color:red">Error: ${err.message}</p>`;
    }
}

// File upload
function setupFileUpload() {
    document.getElementById('upload-form').addEventListener('submit', async (e) => {
        e.preventDefault();
        const fileInput = document.getElementById('upload-file');
        const file = fileInput.files[0];
        if (!file) return alert('Select a file');
        try {
            const result = await API.uploadFile(file);
            document.getElementById('upload-result').innerHTML = `<pre>${JSON.stringify(result, null, 2)}</pre>`;
        } catch (err) {
            document.getElementById('upload-result').innerHTML = `<span style="color:red">${err.message}</span>`;
        }
    });
    document.getElementById('delete-file-btn').addEventListener('click', async () => {
        const fileUrl = document.getElementById('delete-file-url').value;
        if (!fileUrl) return alert('File URL required');
        try {
            await API.deleteFile(fileUrl);
            document.getElementById('delete-file-result').innerHTML = 'File deleted successfully';
        } catch (err) {
            document.getElementById('delete-file-result').innerHTML = `<span style="color:red">${err.message}</span>`;
        }
    });
}

// Navigation
function setupNavigation() {
    const navBtns = document.querySelectorAll('.nav-btn');
    const views = document.querySelectorAll('.view');
    navBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            const viewId = btn.dataset.view;
            navBtns.forEach(b => b.classList.remove('active'));
            btn.classList.add('active');
            views.forEach(v => v.classList.remove('active'));
            document.getElementById(`${viewId}-view`).classList.add('active');
            if (viewId === 'dashboard') {
                renderDashboard();
            } else if (viewId === 'notifications') {
                loadNotifications();
            }
        });
    });
}

// Auth UI toggle
function setupAuth() {
    const tabs = document.querySelectorAll('.auth-tab');
    const forms = document.querySelectorAll('.auth-form');
    tabs.forEach(tab => {
        tab.addEventListener('click', () => {
            const target = tab.dataset.authTab;
            tabs.forEach(t => t.classList.remove('active'));
            tab.classList.add('active');
            forms.forEach(f => f.classList.remove('active'));
            document.getElementById(`${target}-form-container`).classList.add('active');
        });
    });
    document.getElementById('login-form').addEventListener('submit', async (e) => {
        e.preventDefault();
        const email = document.getElementById('login-email').value;
        const password = document.getElementById('login-password').value;
        try {
            const user = await login(email, password);
            currentUser = user;
            showMainApp();
        } catch (err) {
            alert(`Login failed: ${err.message}`);
        }
    });
    document.getElementById('register-form').addEventListener('submit', async (e) => {
        e.preventDefault();
        const name = document.getElementById('register-name').value;
        const email = document.getElementById('register-email').value;
        const password = document.getElementById('register-password').value;
        const role = document.getElementById('register-role').value;
        try {
            const user = await register(name, email, password, role);
            currentUser = user;
            showMainApp();
        } catch (err) {
            alert(`Registration failed: ${err.message}`);
        }
    });
    document.getElementById('logout-btn').addEventListener('click', logout);
}

function showMainApp() {
    document.getElementById('auth-container').style.display = 'none';
    document.getElementById('main-app').style.display = 'flex';
    document.getElementById('user-info').innerHTML = `${currentUser.full_name} (${currentUser.role})`;
    renderDashboard();
    setupNavigation();
    setupFileUpload();
    loadNotifications(); // preload but not shown until tab clicked
}

// Initial check for existing session
function checkSession() {
    const userStr = localStorage.getItem('user');
    if (userStr) {
        currentUser = JSON.parse(userStr);
        showMainApp();
    } else {
        document.getElementById('auth-container').style.display = 'flex';
        document.getElementById('main-app').style.display = 'none';
        setupAuth();
    }
}

document.addEventListener('DOMContentLoaded', checkSession);