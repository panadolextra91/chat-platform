// Go Messenger - Main Application JavaScript

// Configuration
const API_URL = window.location.origin || 'http://localhost:8080';
const WS_URL = (window.location.protocol === 'https:' ? 'wss:' : 'ws:') + '//' + 
    (window.location.host.replace(':8080', ':9093') || 'localhost:9093');

// Application State
const AppState = {
    jwtToken: localStorage.getItem('jwt_token'),
    username: localStorage.getItem('username'),
    ws: null,
    users: new Set(),
    typingUsers: new Map(),
    currentView: 'login' // 'login' or 'chat'
};

// DOM Elements
const elements = {
    loginForm: document.getElementById('loginForm'),
    chatInterface: document.getElementById('chatInterface'),
    loginFormContainer: document.getElementById('loginFormContainer'),
    registerFormContainer: document.getElementById('registerFormContainer'),
    loginFormElement: document.getElementById('loginFormElement'),
    registerForm: document.getElementById('registerForm'),
    showRegister: document.getElementById('showRegister'),
    showLogin: document.getElementById('showLogin'),
    messagesContainer: document.getElementById('messages'),
    messageInput: document.getElementById('messageInput'),
    sendBtn: document.getElementById('sendBtn'),
    fileInput: document.getElementById('fileInput'),
    userList: document.getElementById('userList'),
    typingIndicator: document.getElementById('typingIndicator'),
    currentUser: document.getElementById('currentUser'),
    logoutBtn: document.getElementById('logoutBtn'),
    loginError: document.getElementById('loginError'),
    registerError: document.getElementById('registerError')
};

// Initialize Application
function init() {
    // Check if user is already logged in
    if (AppState.jwtToken && AppState.username) {
        showChatView();
        connectWebSocket();
    } else {
        showLoginView();
    }

    setupEventListeners();
}

// Setup Event Listeners
function setupEventListeners() {
    // Form Toggle
    elements.showRegister.addEventListener('click', (e) => {
        e.preventDefault();
        showRegisterForm();
    });

    elements.showLogin.addEventListener('click', (e) => {
        e.preventDefault();
        showLoginForm();
    });

    // Login
    elements.loginFormElement.addEventListener('submit', async (e) => {
        e.preventDefault();
        const username = document.getElementById('username').value;
        const password = document.getElementById('password').value;
        await handleLogin(username, password);
    });

    // Register
    elements.registerForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const username = document.getElementById('regUsername').value;
        const password = document.getElementById('regPassword').value;
        await handleRegister(username, password);
    });

    // Logout
    elements.logoutBtn.addEventListener('click', handleLogout);

    // Send Message
    elements.sendBtn.addEventListener('click', sendMessage);
    elements.messageInput.addEventListener('keypress', (e) => {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            sendMessage();
        }
    });

    // Auto-resize textarea
    elements.messageInput.addEventListener('input', () => {
        elements.messageInput.style.height = 'auto';
        elements.messageInput.style.height = Math.min(elements.messageInput.scrollHeight, 120) + 'px';
    });

    // File Upload
    elements.fileInput.addEventListener('change', async (e) => {
        const file = e.target.files[0];
        if (file) {
            await uploadFile(file);
            e.target.value = '';
        }
    });

    // Typing Indicator
    let typingTimeout;
    elements.messageInput.addEventListener('input', () => {
        if (AppState.ws && AppState.ws.readyState === WebSocket.OPEN) {
            clearTimeout(typingTimeout);
            // Note: Typing indicators via UDP are handled server-side
            typingTimeout = setTimeout(() => {
                // Typing stopped
            }, 1000);
        }
    });
}

// View Management
function showLoginView() {
    AppState.currentView = 'login';
    elements.chatInterface.classList.add('hidden');
    elements.loginForm.classList.remove('hidden');
    showLoginForm();
}

function showChatView() {
    AppState.currentView = 'chat';
    elements.loginForm.classList.add('hidden');
    elements.chatInterface.classList.remove('hidden');
    elements.currentUser.textContent = `Logged in as: ${AppState.username}`;
    elements.messageInput.focus();
}

function showLoginForm() {
    elements.registerFormContainer.classList.add('hidden');
    elements.loginFormContainer.classList.remove('hidden');
    clearErrors();
}

function showRegisterForm() {
    elements.loginFormContainer.classList.add('hidden');
    elements.registerFormContainer.classList.remove('hidden');
    clearErrors();
}

function clearErrors() {
    elements.loginError.classList.add('hidden');
    elements.registerError.classList.add('hidden');
}

// Authentication
async function handleLogin(username, password) {
    try {
        clearErrors();
        const response = await fetch(`${API_URL}/auth/login`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password })
        });

        if (!response.ok) {
            const error = await response.json();
            showError('loginError', error.error || 'Login failed');
            throw new Error(error.error || 'Login failed');
        }

        const data = await response.json();
        AppState.jwtToken = data.token;
        AppState.username = data.user.username;
        localStorage.setItem('jwt_token', AppState.jwtToken);
        localStorage.setItem('username', AppState.username);

        showChatView();
        connectWebSocket();
    } catch (error) {
        console.error('Login error:', error);
        showError('loginError', error.message);
    }
}

async function handleRegister(username, password) {
    try {
        clearErrors();
        const response = await fetch(`${API_URL}/auth/register`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password })
        });

        if (!response.ok) {
            const error = await response.json();
            showError('registerError', error.error || 'Registration failed');
            throw new Error(error.error || 'Registration failed');
        }

        // Auto-login after successful registration
        await handleLogin(username, password);
    } catch (error) {
        console.error('Registration error:', error);
        showError('registerError', error.message);
    }
}

function handleLogout() {
    localStorage.removeItem('jwt_token');
    localStorage.removeItem('username');
    AppState.jwtToken = null;
    AppState.username = null;
    AppState.users.clear();
    AppState.typingUsers.clear();
    
    if (AppState.ws) {
        AppState.ws.close();
        AppState.ws = null;
    }

    showLoginView();
}

function showError(elementId, message) {
    const errorElement = elements[elementId];
    if (errorElement) {
        errorElement.textContent = message;
        errorElement.classList.remove('hidden');
    }
}

// WebSocket Connection
function connectWebSocket() {
    if (!AppState.jwtToken) {
        console.error('No JWT token available');
        return;
    }

    const wsUrl = `${WS_URL}/ws?token=${AppState.jwtToken}`;
    AppState.ws = new WebSocket(wsUrl);

    AppState.ws.onopen = () => {
        console.log('WebSocket connected');
    };

    AppState.ws.onmessage = (event) => {
        try {
            const message = JSON.parse(event.data);
            handleIncomingMessage(message);
        } catch (error) {
            console.error('Error parsing message:', error);
        }
    };

    AppState.ws.onerror = (error) => {
        console.error('WebSocket error:', error);
    };

    AppState.ws.onclose = () => {
        console.log('WebSocket disconnected');
        // Attempt to reconnect after 3 seconds
        setTimeout(() => {
            if (AppState.jwtToken) {
                connectWebSocket();
            }
        }, 3000);
    };
}

// Message Handling
function handleIncomingMessage(message) {
    // System messages
    if (message.type === 'system') {
        addSystemMessage(message.message);
        return;
    }

    // Typing indicators
    if (message.type === 'typing') {
        handleTypingIndicator(message.user_id);
        return;
    }

    // Regular chat messages
    if (message.sender_id && message.username) {
        if (!AppState.users.has(message.username)) {
            AppState.users.add(message.username);
            updateUserList();
        }
    }

    addMessage(message);
}

function sendMessage() {
    const content = elements.messageInput.value.trim();
    if (!content || !AppState.ws || AppState.ws.readyState !== WebSocket.OPEN) {
        return;
    }

    const message = { content };
    AppState.ws.send(JSON.stringify(message));
    elements.messageInput.value = '';
}

// Message Display
function addMessage(message) {
    // Remove welcome message if it exists
    const welcomeMsg = elements.messagesContainer.querySelector('.text-center.text-gray-500');
    if (welcomeMsg) {
        welcomeMsg.remove();
    }

    const messageDiv = document.createElement('div');
    messageDiv.className = 'flex flex-col space-y-1 fade-in';

    const isOwnMessage = message.sender_id && message.username === AppState.username;
    messageDiv.className = `flex flex-col ${isOwnMessage ? 'items-end' : 'items-start'}`;

    const messageContent = document.createElement('div');
    messageContent.className = `message-bubble max-w-xs lg:max-w-md px-4 py-2 rounded-lg ${
        isOwnMessage 
            ? 'bg-indigo-600 text-white own' 
            : 'bg-white text-gray-800 other shadow-sm'
    }`;

    // Username (only for other users)
    if (!isOwnMessage && message.username) {
        const usernameSpan = document.createElement('div');
        usernameSpan.className = 'text-xs font-semibold mb-1 opacity-80';
        usernameSpan.textContent = message.username;
        messageContent.appendChild(usernameSpan);
    }

    // Message content
    if (message.content) {
        const contentDiv = document.createElement('div');
        contentDiv.className = 'whitespace-pre-wrap';
        contentDiv.textContent = message.content;
        messageContent.appendChild(contentDiv);
    }

    // Media rendering
    if (message.media_url && message.media_type) {
        const mediaDiv = document.createElement('div');
        mediaDiv.className = 'mt-2';
        renderMedia(mediaDiv, message.media_url, message.media_type);
        messageContent.appendChild(mediaDiv);
    }

    messageDiv.appendChild(messageContent);

    // Timestamp
    if (message.created_at) {
        const timeDiv = document.createElement('div');
        timeDiv.className = 'text-xs text-gray-500 mt-1 px-2';
        const date = new Date(message.created_at);
        timeDiv.textContent = date.toLocaleTimeString();
        messageDiv.appendChild(timeDiv);
    }

    elements.messagesContainer.appendChild(messageDiv);
    scrollToBottom();
}

function addSystemMessage(message) {
    const systemDiv = document.createElement('div');
    systemDiv.className = 'text-center text-sm text-yellow-600 italic py-2 fade-in';
    systemDiv.textContent = `[SYSTEM] ${message}`;
    elements.messagesContainer.appendChild(systemDiv);
    scrollToBottom();
}

function renderMedia(container, url, mediaType) {
    switch (mediaType) {
        case 'image':
            const img = document.createElement('img');
            img.src = url;
            img.className = 'max-w-full h-auto rounded cursor-pointer';
            img.alt = 'Shared image';
            img.onclick = () => window.open(url, '_blank');
            container.appendChild(img);
            break;

        case 'video':
            const video = document.createElement('video');
            video.src = url;
            video.controls = true;
            video.className = 'max-w-full h-auto rounded';
            container.appendChild(video);
            break;

        case 'audio':
            const audio = document.createElement('audio');
            audio.src = url;
            audio.controls = true;
            audio.className = 'w-full';
            container.appendChild(audio);
            break;

        case 'file':
            const link = document.createElement('a');
            link.href = url;
            link.download = true;
            link.className = 'text-blue-500 hover:underline inline-flex items-center';
            link.innerHTML = '📁 Download File';
            container.appendChild(link);
            break;

        default:
            const defaultLink = document.createElement('a');
            defaultLink.href = url;
            defaultLink.target = '_blank';
            defaultLink.className = 'text-blue-500 hover:underline';
            defaultLink.textContent = 'Open Link';
            container.appendChild(defaultLink);
    }
}

function scrollToBottom() {
    elements.messagesContainer.scrollTop = elements.messagesContainer.scrollHeight;
}

// User List Management
function updateUserList() {
    elements.userList.innerHTML = '';
    
    if (AppState.users.size === 0) {
        const emptyDiv = document.createElement('div');
        emptyDiv.className = 'text-sm text-gray-500 italic';
        emptyDiv.textContent = 'No other users online';
        elements.userList.appendChild(emptyDiv);
        return;
    }

    AppState.users.forEach(user => {
        const userDiv = document.createElement('div');
        userDiv.className = 'user-item text-sm text-gray-700 py-2 px-2 rounded cursor-pointer';
        userDiv.innerHTML = `<span class="inline-block w-2 h-2 bg-green-500 rounded-full mr-2"></span>${user}`;
        elements.userList.appendChild(userDiv);
    });
}

function handleTypingIndicator(userId) {
    // This would need user ID to username mapping
    // For now, just show a generic typing indicator
    elements.typingIndicator.classList.remove('hidden');
    elements.typingIndicator.innerHTML = '<span class="typing-dots">Someone is typing</span>';
    
    setTimeout(() => {
        elements.typingIndicator.classList.add('hidden');
    }, 3000);
}

// File Upload
async function uploadFile(file) {
    if (!AppState.jwtToken) {
        alert('Please login first');
        return;
    }

    const formData = new FormData();
    formData.append('file', file);

    try {
        const response = await fetch(`${API_URL}/upload`, {
            method: 'POST',
            headers: {
                'Authorization': `Bearer ${AppState.jwtToken}`
            },
            body: formData
        });

        if (!response.ok) {
            throw new Error('Upload failed');
        }

        const data = await response.json();

        // Send message with media via WebSocket
        if (AppState.ws && AppState.ws.readyState === WebSocket.OPEN) {
            const message = {
                content: '',
                media_url: data.url,
                media_type: data.media_type
            };
            AppState.ws.send(JSON.stringify(message));
        }
    } catch (error) {
        console.error('Upload error:', error);
        alert('Failed to upload file: ' + error.message);
    }
}

// Initialize app when DOM is ready
if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
} else {
    init();
}

