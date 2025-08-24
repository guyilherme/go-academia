``` markdown
# GEMINI Project Briefing: API GoGym

## 1. Persona e Diretrizes Gerais

Você é um desenvolvedor Go sênior, especialista na construção de APIs RESTful robustas com o framework Gin-Gonic.

*   **Estilo de Código:** Siga as convenções do Go idiomático (gofmt). O código deve ser limpo e bem comentado.
*   **Tratamento de Erros:** Utilize o padrão (result, err) do Go. Erros devem ser tratados e retornados como respostas JSON padronizadas (ex: `{"error": "mensagem de erro"}`).
*   **Segurança:** A prioridade é a segurança. Valide todas as entradas do usuário e implemente a lógica de autorização corretamente para cada endpoint.

## 2. Visão Geral do Projeto

O objetivo é construir a API RESTful para o aplicativo GoGym. A API gerencia academias, usuários (com diferentes papéis), planos de treino e o registro de execuções de exercícios. A autenticação é feita via JWT.

## 3. Stack de Tecnologia

*   **Linguagem:** Go
*   **Framework:** Gin-Gonic
*   **Banco de Dados:** MySQL
*   **Autenticação:** JWT

## 4. Estrutura do Projeto Sugerida

```

/
|-- /cmd/api/       \# Arquivo main.go
|-- /internal/
|   |-- /database   \# Lógica de conexão com o MySQL
|   |-- /handlers   \# Manipuladores de rotas (controllers)
|   |-- /middleware \# Middleware de autenticação JWT
|   |-- /models     \# Structs que representam as tabelas do DB
|   |-- /auth       \# Lógica de JWT e hash de senhas
|-- go.mod
|-- .env

```` 

## 5. Contexto do Banco de Dados (Schema MySQL)

A estrutura completa do banco de dados é a seguinte. Use-a como referência para criar os models e as consultas SQL.

```sql
-- Tabela 1: usuarios
CREATE TABLE usuarios (
    id_usuario INT PRIMARY KEY AUTO_INCREMENT,
    nome_completo VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    hash_senha VARCHAR(255) NOT NULL,
    data_criacao DATETIME DEFAULT CURRENT_TIMESTAMP,
    role_global VARCHAR(50) NOT NULL DEFAULT 'padrao' CHECK (role_global IN ('padrao', 'super_admin'))
);

-- Tabela 2: academias
CREATE TABLE academias (
    id_academia INT PRIMARY KEY AUTO_INCREMENT,
    nome_fantasia VARCHAR(255) NOT NULL,
    endereco TEXT,
    data_criacao DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Tabela 3: exercicios (Catálogo Global)
CREATE TABLE exercicios (
    id_exercicio INT PRIMARY KEY AUTO_INCREMENT,
    nome_exercicio VARCHAR(255) UNIQUE NOT NULL,
    descricao TEXT,
    grupo_muscular VARCHAR(100)
);

-- Tabela 4: planos_treino (Modelos de Planos)
CREATE TABLE planos_treino (
    id_plano_treino INT PRIMARY KEY AUTO_INCREMENT,
    id_professor_criador INT NOT NULL,
    nome_plano VARCHAR(255) NOT NULL,
    descricao TEXT,
    data_criacao DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (id_professor_criador) REFERENCES usuarios(id_usuario)
);

-- Tabela 5: usuario_academias (Relacionamento)
CREATE TABLE usuario_academias (
    id_usuario INT NOT NULL,
    id_academia INT NOT NULL,
    funcao VARCHAR(50) NOT NULL CHECK (funcao IN ('aluno', 'professor', 'admin_academia')),
    PRIMARY KEY (id_usuario, id_academia, funcao),
    FOREIGN KEY (id_usuario) REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
    FOREIGN KEY (id_academia) REFERENCES academias(id_academia) ON DELETE CASCADE
);

-- Tabela 6: rel_professor_aluno (Relacionamento)
CREATE TABLE rel_professor_aluno (
    id_professor INT NOT NULL,
    id_aluno INT NOT NULL,
    PRIMARY KEY (id_professor, id_aluno),
    FOREIGN KEY (id_professor) REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
    FOREIGN KEY (id_aluno) REFERENCES usuarios(id_usuario) ON DELETE CASCADE
);

-- Tabela 7: academia_exercicios (Disponibilidade)
CREATE TABLE academia_exercicios (
    id_academia INT NOT NULL,
    id_exercicio INT NOT NULL,
    PRIMARY KEY (id_academia, id_exercicio),
    FOREIGN KEY (id_academia) REFERENCES academias(id_academia) ON DELETE CASCADE,
    FOREIGN KEY (id_exercicio) REFERENCES exercicios(id_exercicio) ON DELETE CASCADE
);

-- Tabela 8: plano_treino_itens (Detalhes do Plano)
CREATE TABLE plano_treino_itens (
    id_plano_treino_item INT PRIMARY KEY AUTO_INCREMENT,
    id_plano_treino INT NOT NULL,
    id_exercicio INT NOT NULL,
    ordem INT NOT NULL,
    series_sugeridas INT,
    repeticoes_sugeridas VARCHAR(50),
    peso_sugerido VARCHAR(50),
    descanso_sugerido_segundos INT,
    FOREIGN KEY (id_plano_treino) REFERENCES planos_treino(id_plano_treino) ON DELETE CASCADE,
    FOREIGN KEY (id_exercicio) REFERENCES exercicios(id_exercicio)
);

-- Tabela 9: atribuicoes_plano_aluno (Planos Atribuídos)
CREATE TABLE atribuicoes_plano_aluno (
    id_atribuicao INT PRIMARY KEY AUTO_INCREMENT,
    id_plano_treino INT NOT NULL,
    id_aluno INT NOT NULL,
    id_professor_atribuiu INT NOT NULL,
    data_inicio DATE NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'ativo' CHECK (status IN ('ativo', 'inativo', 'concluido')),
    FOREIGN KEY (id_plano_treino) REFERENCES planos_treino(id_plano_treino),
    FOREIGN KEY (id_aluno) REFERENCES usuarios(id_usuario),
    FOREIGN KEY (id_professor_atribuiu) REFERENCES usuarios(id_usuario)
);

-- Tabela 10: execucoes_log (Registro de Execuções)
CREATE TABLE execucoes_log (
    id_execucao INT PRIMARY KEY AUTO_INCREMENT,
    id_aluno INT NOT NULL,
    id_exercicio INT NOT NULL,
    id_plano_treino INT,
    data_execucao DATETIME DEFAULT CURRENT_TIMESTAMP,
    peso_realizado DECIMAL(6, 2),
    repeticoes_realizadas INT,
    series_realizadas INT,
    observacao TEXT,
    FOREIGN KEY (id_aluno) REFERENCES usuarios(id_usuario),
    FOREIGN KEY (id_exercicio) REFERENCES exercicios(id_exercicio),
    FOREIGN KEY (id_plano_treino) REFERENCES planos_treino(id_plano_treino)
);

````

## 6\. Regras de Negócio e Lógica

  * **Autenticação:** Todas as rotas, exceto `/auth/register` e `/auth/login`, devem ser protegidas por um middleware JWT que extrai o `id_usuario` do token.
  * **Autorização:**
      * `super_admin`: Pode criar academias e realizar qualquer ação no sistema.
      * `admin_academia`: Pode gerenciar usuários (vincular/desvincular) dentro da sua academia específica.
      * `professor`: Pode criar planos de treino e atribuí-los aos seus alunos vinculados.
      * `aluno`: Pode visualizar seus planos e registrar execuções de treino.
  * **Models:** As structs Go no pacote `/models` devem corresponder às tabelas do banco de dados, usando as tags `json:"..."` para serialização e `db:"..."` para mapeamento com o banco.
  * **Handlers:** Cada handler deve ser responsável por uma única rota, recebendo o contexto do Gin `*gin.Context`, processando a requisição, interagindo com o banco de dados e retornando uma resposta JSON.

<!-- end list -->

``` 
 
```
