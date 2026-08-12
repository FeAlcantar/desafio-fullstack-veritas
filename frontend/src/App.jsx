import { useState, useEffect } from 'react'
import './App.css'
import Board from './components/Board'
import TaskForm from './components/TaskForm'
import {
  getTasks,
  createTask,
  updateTask,
  updateTaskStatus,
  deleteTask,
} from './services/api'

function App() {
  const [tasks, setTasks] = useState([])
  const [editingTask, setEditingTask] = useState(null)

  useEffect(() => {
    carregarTarefas()
  }, [])

  async function carregarTarefas() {
    const dados = await getTasks()
    setTasks(dados)
  }

  async function handleCreate(title, description) {
    await createTask(title, description)
    carregarTarefas()
  }

  async function handleEdit(task) {
    setEditingTask(task)
  }

  async function handleUpdate(title, description) {
    await updateTask(editingTask.id, title, description, editingTask.status)
    setEditingTask(null)
    carregarTarefas()
  }

  async function handleDelete(id) {
    await deleteTask(id)
    carregarTarefas()
  }

  async function handleMove(id, novoStatus) {
    await updateTaskStatus(id, novoStatus)
    carregarTarefas()
  }

  return (
    <div className="app">
      <h1>Mini Kanban de Tarefas</h1>

      <TaskForm
        onCreate={handleCreate}
        onUpdate={handleUpdate}
        editingTask={editingTask}
        onCancelEdit={() => setEditingTask(null)}
      />

      <Board
        tasks={tasks}
        onDelete={handleDelete}
        onEdit={handleEdit}
        onMove={handleMove}
      />
    </div>
  )
}

export default App