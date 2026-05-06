const API_BASE = 'http://localhost:8080';

async function testEndpoint(endpoint) {
    const responseEl = document.getElementById('response');
    responseEl.textContent = 'Loading...';
    
    try {
        const response = await fetch(`${API_BASE}${endpoint}`);
        const data = await response.json();
        responseEl.textContent = JSON.stringify(data, null, 2);
    } catch (error) {
        responseEl.textContent = `Error: ${error.message}\n\nMake sure the API server is running on ${API_BASE}`;
    }
}

// Load current month holidays on page load
testEndpoint('/api/holidays/current-month');