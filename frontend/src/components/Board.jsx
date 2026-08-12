import Column from './Column'

function Board({ tasks, onDelete, onEdit, onMove }) {
  const tarefasAFazer = tasks.filter((t) => t.status === 'a_fazer')
  const tarefasEmProgresso = tasks.filter((t) => t.status === 'em_progresso')
  const tarefasConcluidas = tasks.filter((t) => t.status === 'concluida')

  return (
    <div className="board">
      <Column
        title="A Fazer"
        tasks={tarefasAFazer}
        onDelete={onDelete}
        onEdit={onEdit}
        onMove={onMove}
      />
      <Column
        title="Em Progresso"
        tasks={tarefasEmProgresso}
        onDelete={onDelete}
        onEdit={onEdit}
        onMove={onMove}
      />
      <Column
        title="Concluídas"
        tasks={tarefasConcluidas}
        onDelete={onDelete}
        onEdit={onEdit}
        onMove={onMove}
      />
    </div>
  )
}

export default Board