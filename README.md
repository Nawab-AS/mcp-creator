# MCP Creator
![GitHub Releases Downloads Badge](https://img.shields.io/github/downloads/Nawab-AS/mcp-creator/total?label=Total%20Downloads)
A simple app to create and host custom hybrid search MCP servers.

## Intro
One of the main limitations with AI is its limited context window. While this is solved by **agentic RAG**, this is hard to implement for the average (non-technical) user.

> **Agentic RAG** is basically a way to search in a given knowledgebase via an MCP server (hence the name)
>
> The main Algorithm for this is **hybrid search** which means searching by meaning.
> Basically, searching for 'atom splitting' will be the same results as 'nuclear fission'. While this may
> seem insignificant, it cuts token usage by a huge margin.

Now that you know, it now seems obvious that it is extremely useful when searching large knowledgebases such
as internal wikis, class notes, obsidian vaults, etc. However, to create these servers requires a significant amount of technical knowledge and energy.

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


### Settings page
If you click the gear icon, you will reach the settings page. Currently it only has 2 big buttons
1) "Open Storage Directory" --> opens the directory containing all stored files if you like to poke around
2) "Uninstall" --> deletes all saved data from disk and exits. Irreversible.

## Screenshots

#### Home Page
![Home-page.png](./screenshots/Home-page.png)

#### Projects Page
![Projects-page.png](./screenshots/Projects-page.png)

#### Downloading Models
![Downloading-models.png](./screenshots/Downloading-models.png)

#### Creating Projects
![Creating-projects.png](./screenshots/Creating-projects.png)


## Tech Stack
  - Wails (Backend)
  - Node.js (Frontend)
  - Vite (Vue plugin. Frontend)


## Local Development

### Dependencies

To develop the project locally, install:

- [Go](https://go.dev/dl/) 1.27 or newer
- [Node.js](https://nodejs.org/en/download) 22 or newer
- [Wails CLI](https://wails.io/quick-start/installation/#quick-install-5-minutes) v3.1 or later
- [Git](https://git-scm.com/downloads)

Windows x64, macOS 15+, and Linux x86_64/ARM64 are supported. Linux ONNX Runtime wheels require glibc 2.28 or newer. Linux development also require the native GTK and WebKit development packages:

```bash
# debian
sudo apt-get install gcc libgtk-4-dev libwebkitgtk-6.0-dev libsqlite3-dev

# fedora
sudo dnf install gcc gtk4-devel webkitgtk6.0-devel sqlite-devel
```

### Development Setup

```bash
git clone https://github.com/Nawab-AS/mcp-creator.git
cd mcp-creator
```
Assuming you have all the dependencies installed, you are immediately given the following high-level commands:

```bash
wails3 dev         # starts the app with hot reload for both frontend and backend (although backend reload is a bit slower)
wails3 build       # builds the app for the current platform
wails3 task run    # runs the built app for the current platform
wails3 task test   # runs all golang tests for the project
wails3 package     # builds and packages the app for distribution (only really used for github releases)
```

These commands manage the entire build process for you. including frontend and runtime dependencies, Wails bindings, and the Vue frontend compilation.


## AI disclosure
I used AI for researching, writing complex/confusing CSS rules (this includes cross-platform quirks), typescript types (i'm ok with typescript), and a good amount of backend golang (but less than 30%).
