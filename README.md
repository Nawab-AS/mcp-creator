# MCP Creator
![GitHub Releases Downloads Baadge](https://img.shields.io/github/downloads/Nawab-AS/mcp-creator/total?label=Total%20Downloads)


A simple app to create and host custom semantic search MCP servers.

## Intro
One of the main limitations with AI is its limited context window. While this is solved by **agentic RAG**, this is a problem to the average (non-technical) user.

> **Agentic RAG** is basically a way to search in a given knowledgebase via an MCP server (hence the name)
>
> The Algorithm user for this **semantic search** which means searching by meaning.
> Basically, searching for 'atom splitting' will be the same results as 'nuclear fussion'. While this may
> seem insignificant, it cuts token usage by a huge margin.
> Currently, mcp-creator can only index text and markdown files

Now that you know, it now seems obvious that it is extremely useful when searching large knowledgebases such
as internal wikis, class notes (my inspiration), obsidian vaults, etc. However, to create these servers requires a significant amount of technical knowledge and energy.

The aim of this project is to make it very simple to create these MCP servers on consumer-grade hardware and *especially* for non-technical people.


## How to use:
1) Go to the models page and download a model
2) Go to the projects page > create project
Select the model you downloaded and the folder you intend to share in the MCP server
3) Head over the the home page while wait for the project to index
4) Wait until it finishes indexing (This can take a while)
5) Connect it to whatever AI client you want
> Connection Details:
> 
> Transport: Streamable HTTP
>
> URL: Click the URL displayed under your project in the home page to copy it. Or just type it out manually


## Settings page
If you click the gear icon, you will reach the settings page. Currently it only has 2 big buttons
1) "Open Storage Directory" --> opens the directory containing all stored files if you like to poke around
2) "Uninstall" --> deletes all saved data from disk and exits. Irreversible.

## Screenshots

### Home Page
![Home-page.png](./screenshots/Home-page.png)

### Projects Page
![Projects-page.png](./screenshots/Projects-page.png)

### Downloading Models
![Downloading-models.png](./screenshots/Downloading-models.png)

### Creating Projects
![Creating-projects.png](./screenshots/Creating-projects.png)


## Tech Stack
  - Wails (Backend)
  - Node.js (Frontend)
  - Vite (Vue plugin. Frontend)


## Dependencies
If you want to develop the project on your local machine, you need:
  - [Golang](https://go.dev/dl/) (For Wails)
  - [Wails](https://wails.io/docs/gettingstarted/installation) (Backend)
  - [Node.js](https://nodejs.org/en/download) (Frontend)


## Local Development
1) clone the repo
```bash
git clone https://github.com/Nawab-AS/mcp-creator.git
cd ./mcp-creator
```

2) Run it
```bash
wails3 dev
```

Thats it! Amazing, am I right?



## AI disclosure
I used AI for researching, writing complex/confusing CSS rules (this includes cross-platform quirks), typescript types (i'm ok with typescript), and a good amount of backend golang (but less than 30%).
