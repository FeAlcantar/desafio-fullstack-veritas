function TaskCard({ task, onDelete, onEdit, onMove }) {
  return (
    <div className="task-card">
      <h3>{task.title}</h3>
      <p>{task.description}</p>

      <div className="task-card-actions">
        <button onClick={() => onEdit(task)}>Editar</button>
        <button onClick={() => onDelete(task.id)}>Excluir</button>
      </div>

      <div className="task-card-move">
        {task.status !== 'a_fazer' && (
          <button onClick={() => onMove(task.id, 'a_fazer')}>← A Fazer</button>
        )}
        {task.status !== 'em_progresso' && (
          <button onClick={() => onMove(task.id, 'em_progresso')}>Em Progresso</button>
        )}
        {task.status !== 'concluida' && (
          <button onClick={() => onMove(task.id, 'concluida')}>Concluída →</button>
        )}
      </div>
    </div>
  )
}

export default TaskCard