# language: pt

Funcionalidade: Gerenciamento de Tracking
  Como usuário logado
  Quero registrar e gerenciar séries que acompanho
  Para controlar meu progresso

  Contexto:
    Dado que estou autenticado no sistema

  Cenário: Adicionar série como "quero assistir"
    Dado que a série "O Ensaio" existe no catálogo
    Quando eu marco "O Ensaio" como "WANT_TO_WATCH"
    Então a série deve aparecer na minha lista de tracking

  Cenário: Atualizar status e avaliar série
    Dado que a série "O Ensaio" existe no catálogo
    E que eu acompanho "O Ensaio" como "WANT_TO_WATCH"
    Quando eu atualizo o tracking de "O Ensaio" para status "COMPLETED" com nota 8
    E adiciono avaliações das temporadas: 7, 8, 9
    Então o tracking de "O Ensaio" deve ter status "COMPLETED"
    E a nota geral deve ser 8

  Cenário: Listar tracking por status
    Dado que a série "O Ensaio" existe no catálogo
    E que a série "Stranger Things" existe no catálogo
    E que eu acompanho "O Ensaio" como "COMPLETED"
    E que eu acompanho "Stranger Things" como "WANT_TO_WATCH"
    Quando eu listo meu tracking com status "COMPLETED"
    Então devo ver apenas "O Ensaio" na lista de tracking
