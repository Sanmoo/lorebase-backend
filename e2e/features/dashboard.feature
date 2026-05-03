# language: pt

Funcionalidade: Dashboard
  Como usuário logado
  Quero ver um resumo do meu progresso
  Para acompanhar minhas séries

  Contexto:
    Dado que estou autenticado no sistema

  Cenário: Dashboard vazio
    Quando eu acesso o dashboard
    Então devo ver um dashboard com zero séries acompanhadas

  Cenário: Dashboard com séries em diferentes status
    Dado que a série "Stranger Things" existe no catálogo
    E que a série "Breaking Bad" existe no catálogo
    E que eu acompanho "Stranger Things" como "WATCHING"
    E que eu acompanho "Breaking Bad" como "WANT_TO_WATCH"
    Quando eu acesso o dashboard
    Então devo ver "Stranger Things" na seção "watching"
    E devo ver "Breaking Bad" na seção "wantToWatch"
    E o dashboard deve mostrar estatísticas
