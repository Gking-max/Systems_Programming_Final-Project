// Use relative path - this will work from any origin
const API_BASE = '';

async function testEndpoint(endpoint) {
    const responseEl = document.getElementById('response');
    responseEl.textContent = 'Loading...';
    
    try {
        const response = await fetch(`${API_BASE}${endpoint}`);
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        const data = await response.json();
        responseEl.textContent = JSON.stringify(data, null, 2);
    } catch (error) {
        responseEl.textContent = `Error: ${error.message}\n\nMake sure the API server is running and try:\ncurl http://localhost:8080${endpoint}`;
    }
}

// Load current month holidays on page load
testEndpoint('/api/holidays/current-month');