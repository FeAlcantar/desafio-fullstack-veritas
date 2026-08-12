import TaskCard from './TaskCard'

function Column({ title, tasks, onDelete, onEdit, onMove }) {
  return (
    <div className="column">
      <h2>{title} ({tasks.length})</h2>

      <div className="column-tasks">
        {tasks.length === 0 && <p className="empty-message">Nenhuma tarefa aqui</p>}

        {tasks.map((task) => (
          <TaskCard
            key={task.id}
            task={task}
            onDelete={onDelete}
            onEdit={onEdit}
            onMove={onMove}
          />
        ))}
      </div>
    </div>
  )
}

export default Column