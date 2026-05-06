# language: pt

Funcionalidade: Busca de Séries
  Como usuário logado
  Quero buscar séries por título
  Para descobrir conteúdo novo

  Contexto:
    Dado que estou autenticado no sistema

  Cenário: Buscar série existente
    Dado que a série "O Ensaio" existe no catálogo
    Quando eu busco por "O Ensaio"
    Então devo encontrar "O Ensaio" nos resultados

  Cenário: Ver detalhes de uma série
    Dado que a série "Game of Thrones" existe no catálogo
    Quando eu vejo os detalhes de "Game of Thrones"
    Então devo ver o título "Game of Thrones"
    E devo ver uma descrição
    E devo ver o gênero "Drama"
    E devo ver o número de temporadas

  Cenário: Buscar série desconhecida, ver detalhes e recuperar temporadas na busca
    Quando eu busco por "A dona da bola"
    Então devo encontrar "A dona da bola" nos resultados
    Quando eu vejo os detalhes de "A dona da bola"
    Então devo ver o título "A dona da bola"
    E devo ver uma descrição
    E devo ver o número de temporadas
    Quando eu busco por "A dona da bola"
    Então devo encontrar "A dona da bola" com o número de temporadas
