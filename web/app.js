// Todo App - Frontend JavaScript
// Interacts with the REST API to manage todos

const API_BASE = '/api/todos';

// DOM Elements
const todoForm = document.getElementById('todo-form');
const todoInput = document.getElementById('todo-input');
const todoList = document.getElementById('todo-list');
const emptyState = document.getElementById('empty-state');
const loadingState = document.getElementById('loading-state');
const errorMessage = document.getElementById('error-message');
const todoCount = document.getElementById('todo-count');

// State
let todos = [];

// Initialize app
document.addEventListener('DOMContentLoaded', () => {
    fetchTodos();
    setupEventListeners();
});

// Setup event listeners
function setupEventListeners() {
    todoForm.addEventListener('submit', handleSubmit);
}

// Fetch all todos from API
async function fetchTodos() {
    showLoading(true);
    hideError();
    
    try {
        const response = await fetch(API_BASE);
        if (!response.ok) {
            throw new Error('Failed to fetch todos');
        }
        const data = await response.json();
        todos = data.todos || [];
        renderTodos();
    } catch (error) {
        showError('Failed to load todos. Please try again.');
        console.error('Fetch error:', error);
    } finally {
        showLoading(false);
    }
}

// Create a new todo
async function createTodo(title) {
    hideError();
    
    try {
        const response = await fetch(API_BASE, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ title }),
        });
        
        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.message || 'Failed to create todo');
        }
        
        const data = await response.json();
        todos.unshift(data.todo); // Add to beginning (newest first)
        renderTodos();
        todoInput.value = '';
        todoInput.focus();
    } catch (error) {
        showError(error.message);
        console.error('Create error:', error);
    }
}

// Toggle todo completion status
async function toggleTodo(id, completed) {
    hideError();
    
    try {
        const response = await fetch(`${API_BASE}/${id}`, {
            method: 'PATCH',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ completed }),
        });
        
        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.message || 'Failed to update todo');
        }
        
        const data = await response.json();
        const index = todos.findIndex(t => t.id === id);
        if (index !== -1) {
            todos[index] = data.todo;
            renderTodos();
        }
    } catch (error) {
        showError(error.message);
        console.error('Toggle error:', error);
        // Revert UI on error
        renderTodos();
    }
}

// Delete a todo
async function deleteTodo(id) {
    hideError();
    
    // Optimistic UI update
    const originalTodos = [...todos];
    todos = todos.filter(t => t.id !== id);
    renderTodos();
    
    try {
        const response = await fetch(`${API_BASE}/${id}`, {
            method: 'DELETE',
        });
        
        if (!response.ok && response.status !== 204) {
            const error = await response.json();
            throw new Error(error.message || 'Failed to delete todo');
        }
    } catch (error) {
        // Revert on error
        todos = originalTodos;
        renderTodos();
        showError(error.message);
        console.error('Delete error:', error);
    }
}

// Handle form submission
function handleSubmit(event) {
    event.preventDefault();
    const title = todoInput.value.trim();
    
    if (title) {
        createTodo(title);
    }
}

// Render todos to the DOM
function renderTodos() {
    // Clear current list
    todoList.innerHTML = '';
    
    // Show/hide empty state
    if (todos.length === 0) {
        emptyState.hidden = false;
        todoList.hidden = true;
    } else {
        emptyState.hidden = true;
        todoList.hidden = false;
        
        // Render each todo
        todos.forEach((todo, index) => {
            const li = createTodoElement(todo, index);
            todoList.appendChild(li);
        });
    }
    
    // Update count
    updateTodoCount();
}

// Create a todo list item element
function createTodoElement(todo, index) {
    const li = document.createElement('li');
    li.className = `todo-item ${todo.completed ? 'completed' : ''}`;
    li.style.animationDelay = `${index * 0.05}s`;
    
    li.innerHTML = `
        <label class="checkbox-wrapper">
            <input type="checkbox" ${todo.completed ? 'checked' : ''}>
            <span class="checkbox-custom"></span>
        </label>
        <span class="todo-title">${escapeHtml(todo.title)}</span>
        <button class="delete-btn" aria-label="Delete todo">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M3 6h18M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2m3 0v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6h14"></path>
            </svg>
        </button>
    `;
    
    // Add event listeners
    const checkbox = li.querySelector('input[type="checkbox"]');
    checkbox.addEventListener('change', () => {
        toggleTodo(todo.id, checkbox.checked);
    });
    
    const deleteBtn = li.querySelector('.delete-btn');
    deleteBtn.addEventListener('click', () => {
        deleteTodo(todo.id);
    });
    
    return li;
}

// Update todo count display
function updateTodoCount() {
    const total = todos.length;
    const completed = todos.filter(t => t.completed).length;
    const remaining = total - completed;
    
    if (total === 0) {
        todoCount.textContent = '';
    } else if (remaining === 0) {
        todoCount.textContent = `All ${total} todos completed!`;
    } else {
        todoCount.textContent = `${remaining} of ${total} todos remaining`;
    }
}

// Show/hide loading state
function showLoading(show) {
    loadingState.hidden = !show;
    if (show) {
        todoList.hidden = true;
        emptyState.hidden = true;
    }
}

// Show error message
function showError(message) {
    errorMessage.textContent = message;
    errorMessage.hidden = false;
}

// Hide error message
function hideError() {
    errorMessage.hidden = true;
}

// Escape HTML to prevent XSS
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

