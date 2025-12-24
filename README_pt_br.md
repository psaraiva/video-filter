# 🧪 Video Filtro POC: Autonomia e Conforto Visual via IA

[![Language: English](https://img.shields.io/badge/Idioma-English-blue?style=flat-square)](./README.md)

### 🚩 Situação e Desafio
Assistir a um filme deveria ser um momento de relaxamento e imersão. No entanto, para pessoas com fobias específicas (como a **aracnofobia**), essa experiência é frequentemente interrompida pela apreensão. O espectador precisa ficar "em guarda", tentando adivinhar quando um elemento sensível aparecerá para desviar o olhar ou avançar o vídeo, perdendo o fio da meada.

### 🎯 O Objetivo
Esta **Proof of Concept (POC)** demonstra como a tecnologia pode devolver a **autonomia ao usuário**. Em vez de o espectador ter de gerir o seu medo manualmente, ele define a sua preferência e o sistema orquestra a entrega do conteúdo de forma personalizada e automática.

### 🎥 Experiência com filtros
![Demonstração do Filtro](./assets/demo.gif)
> *O usuário escolhe o filtro desejado. O vídeo flui normalmente e, nos momentos identificados pela IA, a transição para a versão protegida (Blur ou Block) ocorre de forma transparente, mantendo a continuidade da obra.*

### 🎥 Blur
![Demonstração do Filtro](./assets/spider-blur.png)

### 🎥 Block
![Demonstração do Filtro](./assets/spider-block.png)

---

## 🧠 Recursos de conteúdo: Veo + YOLO + OpenCV

Os recursos usados nesta POC residem na preparação inteligente dos ativos, dividida em três frentes tecnológicas:

1.  **Geração (Google Veo):** O vídeo original utilizado nesta demonstração foi gerado via **Google Veo**, a avançada IA generativa de vídeo do Google, permitindo a criação de cenários realistas sob medida para o teste de detecção.
2.  **Detecção (YOLOv8/v11):** Utilizamos modelos de **Deep Learning** para escanear o vídeo original e mapear, com precisão, cada aparição do elemento sensível. O resultado é um índice de metadados (`spider-detections.json`) que orienta o servidor.
3.  **Processamento de Imagem (OpenCV):** Através da biblioteca **OpenCV**, geramos as variações de proteção. Onde a IA detecta um objeto, o OpenCV aplica filtros espaciais:
    * **Blur:** Suavização gaussiana de alta densidade para descaracterizar o objeto sem remover o contexto da cena.
    * **Block:** Ocultação total através de máscaras sólidas para casos de sensibilidade extrema.

---

## 🏗️ Engenharia de Entrega (Go)

Diferente de abordagens que exigem o reprocessamento de vídeos inteiros, esta POC utiliza **Roteamento Inteligente de Segmentos**:

* **Manifestos Dinâmicos**: O servidor Go reconstrói o arquivo de streaming (`.m3u8`) em tempo real para cada sessão.
* **Zero-Latency Switching**: O sistema alterna entre os segmentos originais e os processados pelo OpenCV sem interrupções. Isso garante que o usuário assista relaxado, com o sistema gerenciando os gatilhos visualmente.

---

## ⚖️ Uso Ético e Direitos Autorais
Este projeto é um laboratório técnico. A aplicação desta técnica deve respeitar os **direitos autorais** das obras. Esta POC é destinada ao uso em vídeos próprios, conteúdos gerados por IA ou em domínio público, onde houver autorização explícita para modificação e criação de visualizações personalizadas.

---

## 🛠️ Como Executar (Docker)

O projeto é totalmente containerizado para garantir a execução imediata e consistente.

1.  **Build**:
    ```bash
    docker build -t video-filter-poc .
    ```
2.  **Run**:
    ```bash
    docker run -p 8080:8080 video-filter-poc
    ```

_Este documento foi gerado com o auxílio do Gemini._