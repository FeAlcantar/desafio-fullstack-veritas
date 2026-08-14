\# Mini Kanban de Tarefas — Desafio Fullstack Veritas



Aplicação de Kanban simples desenvolvida como parte do processo seletivo de estágio da Veritas Consultoria Empresarial. Permite criar, editar, mover entre colunas e excluir tarefas, com backend em Go e frontend em React.



\## Tecnologias utilizadas



\- \*\*Backend:\*\* Go (biblioteca padrão `net/http`, sem framework externo)

\- \*\*Frontend:\*\* React + Vite

\- \*\*Armazenamento:\*\* em memória (map protegido por mutex)

\- \*\*Identificadores:\*\* UUID (pacote `google/uuid`)



\## Como rodar o projeto



O projeto tem duas partes que precisam rodar ao mesmo tempo, em terminais separados.



\### 1. Backend



```bash

cd backend

go mod tidy

go run main.go

```



O servidor sobe em `http://localhost:8080`.



\### 2. Frontend



Em outro terminal:



```bash

cd frontend

npm install

npm run dev

```



A aplicação abre em `http://localhost:5173`.



Com os dois rodando, é só acessar o endereço do frontend no navegador.



\## Estrutura do projeto



```

desafio-fullstack-veritas/

├── backend/

│   ├── main.go            → ponto de entrada, configura rotas e CORS

│   ├── models/             → definição da entidade Task

│   ├── storage/             → armazenamento em memória com controle de concorrência

│   └── handlers/            → lógica dos endpoints HTTP

├── frontend/

│   └── src/

│       ├── components/     → Board, Column, TaskCard, TaskForm

│       ├── services/        → funções que consomem a API do backend

│       └── App.jsx          → componente principal, gerencia o estado das tarefas

└── docs/

&#x20;   └── user-flow.png        → diagrama do fluxo de uso do sistema

```



\## Decisões técnicas



\*\*Armazenamento em memória:\*\* optei por guardar as tarefas em um `map` em memória, em vez de um banco de dados, dado o escopo e o prazo do desafio. Para proteger contra acesso concorrente (múltiplas requisições simultâneas), uso um `sync.RWMutex`, permitindo leituras simultâneas mas exclusividade nas escritas. Numa evolução real do projeto, o próximo passo seria trocar essa camada por um banco como PostgreSQL, mantendo a mesma interface de métodos (`GetAll`, `Create`, `Update`, `Delete`), sem precisar alterar os handlers.



\*\*Sem framework HTTP:\*\* o backend usa só a biblioteca padrão `net/http`, sem Gin, Chi ou similar. Para o tamanho do projeto, isso evita uma dependência a mais e deixa claro o roteamento manual e o tratamento dos métodos HTTP.



\*\*Regras de negócio no backend:\*\* o status inicial de uma tarefa nova (`a\_fazer`) e a data de criação são sempre definidos pelo servidor, nunca aceitos do cliente — isso evita que o frontend (ou uma chamada direta à API) manipule esses valores indevidamente.



\*\*Sem drag-and-drop:\*\* a movimentação de tarefas entre colunas é feita por botões (ex: "Em Progresso", "Concluída →"), em vez de arrastar e soltar. Prioriza a funcionalidade central do CRUD e a fluidez entre colunas dentro do prazo disponível, mantendo a experiência simples e intuitiva.



\*\*Nomenclatura em português no frontend:\*\* as colunas exibidas ao usuário seguem os nomes do edital ("A Fazer", "Em Progresso", "Concluídas"), enquanto os valores internos de status (`a\_fazer`, `em\_progresso`, `concluida`) trafegam entre frontend e backend como identificadores estáveis.



\*\*Atualização por recarregamento:\*\* após cada ação (criar, editar, mover, excluir), o frontend busca a lista completa de tarefas novamente da API, em vez de atualizar o estado local manualmente. Essa abordagem é mais simples e garante que a tela sempre reflita o estado real do servidor. Para um projeto maior, valeria considerar atualização otimista do estado local.



\## Fluxo de uso



O diagrama completo está em `docs/user-flow.png`. Resumo do ciclo de vida de uma tarefa:



1\. Usuário cria uma tarefa (título + descrição) → ela nasce na coluna "A Fazer"

2\. Usuário move a tarefa entre colunas conforme avança o trabalho

3\. Usuário pode editar título/descrição a qualquer momento

4\. Usuário pode excluir a tarefa a partir de qualquer coluna

o

