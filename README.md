```` markdown
# API de Gestão de Treinos - GoGym

## 1. Visão Geral

**GoGym** é uma API RESTful desenvolvida em Go para gerenciar academias, professores, alunos e seus planos de treino. O sistema permite que professores criem modelos de treino, atribuam-nos a alunos e que os alunos registrem suas execuções, acompanhando o progresso.

A API é projetada para ser consumida por um aplicativo cliente (mobile ou web) e utiliza autenticação baseada em JWT para proteger seus endpoints.

## 2. Stack de Tecnologia

-   **Linguagem:** Go (Golang)
-   **Framework Web:** Gin-Gonic
-   **Banco de Dados:** MySQL
-   **Autenticação:** JSON Web Tokens (JWT)

## 3. Estrutura do Banco de Dados

A estrutura completa do banco de dados, incluindo tabelas, relacionamentos e tipos de dados, está definida no arquivo `gym_sql_structure_mysql.sql`.

## 4. Endpoints da API

Todas as rotas, exceto `/auth/login` e `/auth/register`, são protegidas e requerem um token JWT no cabeçalho `Authorization: Bearer <token>`.

### Autenticação (`/auth`)

-   `POST /auth/register`: Registra um novo usuário.
-   `POST /auth/login`: Autentifica um usuário e retorna um token JWT.

### Usuários (`/users`)

-   `GET /users/me`: Retorna os detalhes do usuário atualmente autenticado.

### Academias (`/academias`)

-   `POST /academias`: Cria uma nova academia (Apenas `super_admin`).
-   `GET /academias`: Lista todas as academias disponíveis(`aluno` e `professor`).
-   `GET /academias/:id`: Obtém detalhes de uma academia específica(`aluno` e `professor`).
-   `POST /academias/:id/vincular`: Vincula um usuário a uma academia com uma função (aluno, professor, admin_academia).

### Planos de Treino (`/planos`)

-   `POST /planos`: Cria um novo modelo de plano de treino (`professor` e `admin_academia`).
-   `GET /planos`: Lista os planos de treino criados na academia que o `professor` e `admin_academia` tem vinculação. Se for `super_admin`, lista todos os planos e pode filtrar pelo id de uma academia.
-   `GET /planos/:id`: Obtém os detalhes e exercícios de um plano de treino. Se o usuário for `professor` ou `admin_academia`, só obter planos da sua academia. Se for `super_admin`, pode obter dados de qualquer plano
-   `POST /planos/:id/atribuir`: Atribui um plano a um aluno. Se o usuário for `professor` ou `admin_academia` ele só pode fazer isso a planos da sua academia.

### Alunos (`/alunos`)

-   `GET /alunos/:id/planos`: Lista os planos de treino ativos de um aluno.
-   `GET /alunos/:id/execucoes`: Retorna o histórico de treinos executados por um aluno.

### Execuções (`/execucoes`)

-   `POST /execucoes`: Um aluno registra a execução de um exercício.
-   `GET /execucoes`: Lista as execuções de exercícios, com opção de filtro.

## 5. Como Executar o Projeto

1.  **Clone o repositório:**
    ```bash
    git clone <url-do-seu-repositorio>
    cd <nome-do-projeto>
    ```

2.  **Configure o Banco de Dados:**
    -   Crie um banco de dados MySQL.
    -   Execute o script `gym_sql_structure_mysql.sql` para criar todas as tabelas.

    **Opção: Rodando o Banco de Dados com Docker**

    Se preferir, você pode rodar uma instância do MySQL localmente usando Docker.

    1.  **Crie um volume para persistir os dados:**
        ```bash
        docker volume create mysql-dados
        ```

    2.  **Inicie o container MySQL:**
        ```bash
        docker run --name meu-mysql -p 3306:3306 -v mysql-dados:/var/lib/mysql -e MYSQL_ROOT_PASSWORD=sua-senha-secreta -d mysql:latest
        ```
        - Lembre-se de substituir `sua-senha-secreta` por uma senha forte.
        - O banco de dados estará acessível em `localhost:3306`.


3.  **Variáveis de Ambiente:**
    -   Crie um arquivo `.env` na raiz do projeto com as seguintes variáveis:
        ```
        DB_USER=seu_usuario_mysql
        DB_PASSWORD=sua_senha_mysql
        DB_HOST=localhost
        DB_PORT=3306
        DB_NAME=seu_banco_de_dados
        JWT_SECRET_KEY=sua_chave_secreta_super_forte
        ```

4.  **Instale as dependências:**
    ```bash
    go mod tidy
    ```

5.  **Execute o servidor:**
    ```bash
    go run main.go
    ```
    O servidor estará rodando em `http://localhost:8080`.

````