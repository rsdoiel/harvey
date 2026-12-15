---
title: harvey
abstract: |-
  Harvey is an agent REPL written in Go and designed to use an Ollama (or hailo-ollama) server to access language models locally. It is a terminal based application.

  The Harvey name was inspired by the play of that name by Mary Chase. I saw parallels between the story Harvey and my personal language model agent.  Many people think of agents only in the context of very big companies. I think small models running on small or tiny computers are an opportunity. Harvey, is a small agent for small and tiny computers and is a play on a mythic creature. Harvey is a Púca, a software Púca. Harvey can be fun for those who take time for it. It runs on a little computers. Have an adventure and some fun with Harvey.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903



repository_code: https://github.com/rsdoiel/harvey
version: 0.0.20
license_url: https://www.gnu.org/licenses/agpl-3.0.txt

programming_language:
  - Go >= 1.27.4


date_released: 2026-10-20
---

About this software
===================

## harvey 0.0.20

Recalled knowledge names what it rests on. When harvey injects an observation, record or document match from the knowledge base, it adds a `Cited:` list of the works that row cites (title and identifier); a retracted source is marked RETRACTED with its note, and the row is kept so the model does not lean on it and you hear about it. Rows that cite nothing are unchanged.

harvey now requires knowledge v0.0.25 (was v0.0.20), which also takes fountain v1.0.3.

## Authors

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)






Harvey is an agent REPL written in Go and designed to use an Ollama (or hailo-ollama) server to access language models locally. It is a terminal based application.

The Harvey name was inspired by the play of that name by Mary Chase. I saw parallels between the story Harvey and my personal language model agent.  Many people think of agents only in the context of very big companies. I think small models running on small or tiny computers are an opportunity. Harvey, is a small agent for small and tiny computers and is a play on a mythic creature. Harvey is a Púca, a software Púca. Harvey can be fun for those who take time for it. It runs on a little computers. Have an adventure and some fun with Harvey.

- [License](https://www.gnu.org/licenses/agpl-3.0.txt)
- [Code Repository](https://github.com/rsdoiel/harvey)
  - [Issue Tracker](https://github.com/rsdoiel/harvey/issues)

## Programming languages

- Go >= 1.27.4




## Software Requirements

- Go >= 1.27.4
- Ollama plus Ollama models
- kb (github.com/rsdoiel/knowledge) >= 0.0.34
- github.com/rsdoiel/fountain >= 1.0.5
- github.com/rsdoiel/termlib >= 0.0.12


## Software Suggestions

- CMTools >= 0.0.45
- Pandoc >= 3.9
- GNU Make >= 3.8


