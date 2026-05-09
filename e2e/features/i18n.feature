# language: pt

Funcionalidade: Internacionalização
  Como usuário logado
  Quero receber resultados no meu idioma
  Para ter uma experiência localizada

  Contexto:
    Dado que estou autenticado no sistema

  Cenário: Busca retorna resultados com Accept-Language: pt-BR
    Dado que a série "O Ensaio" existe no catálogo
    Quando faço `GET /series?q=O Ensaio` com header "Accept-Language: pt-BR"
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {"tmdbId": "<any-number>"}
      ]
    }
    """

  Cenário: Busca retorna resultados com Accept-Language: en-US
    Dado que a série "O Ensaio" existe no catálogo
    Quando faço `GET /series?q=O Ensaio` com header "Accept-Language: en-US"
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {"tmdbId": "<any-number>"}
      ]
    }
    """

  Cenário: Busca sem header Accept-Language usa default (pt-BR)
    Dado que a série "O Ensaio" existe no catálogo
    Quando faço `GET /series?q=O Ensaio`
    Então o status é `200`
    E o body da resposta contém:
    """
    {
      "items": [
        {"tmdbId": "<any-number>"}
      ]
    }
    """
