# language: pt

Funcionalidade: Busca de Filmes
  Como usuário logado
  Quero buscar filmes por título
  Para descobrir conteúdo novo

  Contexto:
    Dado que estou autenticado no sistema

  Cenário: Buscar filme existente
    Quando faço `GET /movies?q=Inception`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {
          "tmdbId": 27205,
          "title": "Inception"
        }
      ]
    }
    """

  Cenário: Ver detalhes de um filme no catálogo
    Dado que o filme "Inception" existe no catálogo
    Quando faço `GET /movies/27205`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "movieId": "27205",
      "tmdbId": "27205",
      "title": "Inception",
      "overview": "<any-string>",
      "posterPath": "<any-string>",
      "genre": "<any-string>",
      "runtime": 148,
      "releaseDate": "2010-07-15",
      "language": "en"
    }
    """

  Cenário: Buscar filme desconhecido
    Quando faço `GET /movies?q=zzzzznonexistentmoviexyz`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [],
      "count": 0
    }
    """
