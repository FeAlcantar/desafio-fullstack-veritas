const API_URL = 'http://localhost:8080'

export async function getTasks() {
  const response = await fetch(`${API_URL}/tasks`)
  return response.json()
}

export async function createTask(title, description) {
  const response = await fetch(`${API_URL}/tasks`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ title, description }),
  })
  return response.json()
}

export async function updateTask(id, title, description, status) {
  const response = await fetch(`${API_URL}/tasks/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ title, description, status }),
  })
  return response.json()
}

export async function updateTaskStatus(id, status) {
  const response = await fetch(`${API_URL}/tasks/${id}/status`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ status }),
  })
  return response.json()
}

export async function deleteTask(id) {
  await fetch(`${API_URL}/tasks/${id}`, {
    method: 'DELETE',
  })
}