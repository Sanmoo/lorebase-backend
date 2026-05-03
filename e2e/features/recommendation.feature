# language: pt

Funcionalidade: Recomendações
  Como usuário logado
  Quero receber recomendações personalizadas
  Para descobrir o que assistir

  Contexto:
    Dado que estou autenticado no sistema

  Cenário: Recomendação sem tracking
    Quando eu peço a próxima recomendação
    Então devo ser informado que não há recomendações disponíveis

  Cenário: Recomendação com séries na lista
    Dado que a série "O Ensaio" existe no catálogo
    E que eu acompanho "O Ensaio" como "WANT_TO_WATCH"
    Quando eu peço a próxima recomendação
    Então devo receber uma recomendação
