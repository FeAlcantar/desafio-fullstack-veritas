import { useState, useEffect } from 'react'

function TaskForm({ onCreate, onUpdate, editingTask, onCancelEdit }) {
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')

  useEffect(() => {
    if (editingTask) {
      setTitle(editingTask.title)
      setDescription(editingTask.description)
    } else {
      setTitle('')
      setDescription('')
    }
  }, [editingTask])

  function handleSubmit(e) {
    e.preventDefault()

    if (title.trim() === '') {
      alert('O título é obrigatório')
      return
    }

    if (editingTask) {
      onUpdate(title, description)
    } else {
      onCreate(title, description)
    }

    setTitle('')
    setDescription('')
  }

  return (
    <form className="task-form" onSubmit={handleSubmit}>
      <input
        type="text"
        placeholder="Título da tarefa"
        value={title}
        onChange={(e) => setTitle(e.target.value)}
      />
      <input
        type="text"
        placeholder="Descrição"
        value={description}
        onChange={(e) => setDescription(e.target.value)}
      />

      <button type="submit">
        {editingTask ? 'Salvar edição' : 'Confirmar'}
      </button>

      {editingTask && (
        <button type="button" onClick={onCancelEdit}>
          Cancelar
        </button>
      )}
    </form>
  )
}

export default TaskForm