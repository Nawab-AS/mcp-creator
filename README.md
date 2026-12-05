# MCP Creator
![GitHub Releases Downloads Badge](https://img.shields.io/github/downloads/Nawab-AS/mcp-creator/total?label=Total%20Downloads)
A simple app to create and host custom hybrid search MCP servers.

## Intro
One of the main limitations with AI is its limited context window. While this is solved by **agentic RAG**, this is hard to implement for the average (non-technical) user.

> **Agentic RAG** is basically a way to search in a given knowledgebase via an MCP server (hence the name)
>
> The main Algorithm for this is **hybrid search** which means searching by meaning.
> Basically, searching for 'atom splitting' will be the same results as 'nuclear fusion'. While this may
> seem insignificant, it cuts token usage by a huge margin.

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


## Development Dependencies

To develop the project locally, install:

- [Go](https://go.dev/dl/) 1.27 or newer
- [Node.js](https://nodejs.org/en/download) 22 or newer
- [Wails v3](https://wails.io/docs/gettingstarted/installation)

Windows x64, macOS Apple Silicon (macOS 14+), and Linux x86_64/ARM64 are supported. Linux ONNX Runtime wheels require glibc 2.28 or newer. Linux development builds also require the native GTK and WebKit development packages:

```bash
# debian
sudo apt-get install gcc libgtk-3-dev libwebkit2gtk-4.0-dev libsqlite3-dev

# fedora
sudo dnf install gcc gtk3-devel webkit2gtk4.1-devel sqlite-devel
```

## Local Development

#### Clone the repo:

```bash
git clone https://github.com/Nawab-AS/mcp-creator.git
cd mcp-creator
```

#### Install the Wails CLI if you do not already have it:

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
```

#### Start the desktop app with hot reload:

```bash
wails3 dev -config ./build/config.yml -port 9245
```

The equivalent Taskfile command is:
```bash
wails3 task dev
```

#### To build or run the application for the current desktop platform:

```bash
wails3 task build
wails3 task run
```

The build process installs frontend dependencies, regenerates Wails bindings, builds the Vue frontend, and compiles the Go desktop application. 

#### For a frontend-only build:

```bash
npm --prefix frontend run build
```



## AI disclosure
I used AI for researching, writing complex/confusing CSS rules (this includes cross-platform quirks), typescript types (i'm ok with typescript), and a good amount of backend golang (but less than 30%).
