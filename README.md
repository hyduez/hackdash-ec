> [!IMPORTANT]
> This a proof-of-concept I made for the 2nd interview of [manifesto.hackclub.com](https://manifesto.hackclub.com), not a real project on long term support expected. 

!!**Test it now with ssh hackdash.dousec.org**!! Avaliable just for a month, enough to be reviewed by hc staff :)

<div align="center">
  <h1>
    Hackdash
  </h1>
  Build your own TUI Monitor and Represent your Country!
</div>

<br />

![](/assets/image.png)

- [How to Use](#how-to-use)
- [Building the Project](#building-the-project)
- [Publish a Release](#publish-a-release)
- [Documentation](#documentation)
  - How to Connect to my SSH server
  - How to Deploy my SSH server on my VPS/Server
  - How do I Understand How BubbleTea Works?
  - [Libraries Used](#libraries-used)

###### Starter Kit to make TUIs using BubbleTea Framework and Go as programming language. Don't be afraid of exploring every file or breaking things, it's the only way we can learn.

## How to Use
```
Usage:
  hackdash-ec [flags]
  hackdash-ec [command]

Available Commands:
  help        Help about any command
  serve       Run a ssh-server on your network

Flags:
  -h, --help   help for hackdash-ec

Use "hackdash-ec [command] --help" for more information about a command.
```

## Building the Project
```shell
$ go mod tidy # installing libraries
$ go build -o hackdash-ec # required to build the cli
$ ./hackdash-ec # run the bubbletea standalone
$ ./hackdash-ec serve # deploy ssh server with wish
```

## Publish a Release
Just create a tag on your repository that match the v* regex (i.e. `v1.0.0`), a github's action will be executed and compile your code. you can see more on the `.go=oreleaser.yaml` file.

## Documentation

<details>
    <summary>How to Connect to my SSH server</summary>
    When you execute <code>hackdash-ec serve</code>, without -p flag, your default port is [::1]:2020. Execute this command from another session: <code>ssh localhost -p 2020</code> (localhost/127.0.0.1 to access your loopback ip or if you use another machine on your network, its LAN ipv4) and you will log in. 
</details>

<details>
    <summary>How to Deploy my SSH server on my VPS/Server</summary>
    You will need first a public IPv4, almost any server provider gives it free, even Oclare Free Tier. Otherwise, you can use a IPv6 (more common avaliable on latam for free to home networks) but you will need knowledge on how to deploy it.<br><br>
    Then just compile/copy the binary to your vps and run it. Create a system service if you want it running even when the machine reboots.<br><br>
    Be carefully on not disabling your real openssh service (which uses port 22), otherwise you will loose total access to your server.<br><br>
    Add a DNS Record on your domain, pointing to your server's IPv4 without proxied option enabled.
</details>

<details>
    <summary>How do I Understand How BubbleTea Works?</summary>
    BubbleaTea follows the Elm Architecture, which is a few words: you renderize something, then you receive a msg (update) and you follow the loop. You can create your own msgs and logic.<br><br>
    primary functions on this frameworks are: `View()`, `Update()` and `Init()`. a model is the state (variables) that your app can storage. it's a good practice to store your styles on your model, in that way you can reutilize them on any place of your code.
</details>

### Libraries Used
- [BubbleTea](https://github.com/charmbracelet/bubbletea) -> framework to make TUIs, [examples](https://github.com/charmbracelet/bubbletea/tree/main/examples#readme)
- [Bubbles](https://github.com/charmbracelet/bubbles) -> UI library for bubbletea, [examples](https://github.com/charmbracelet/bubbles/tree/main#readme)
- [LipGloss](https://github.com/charmbracelet/lipgloss) -> Styles library for bubbletea, [examples](https://github.com/charmbracelet/lipgloss/tree/main/examples)
- [Wish](https://github.com/charmbracelet/wish) -> SSH server library for Go, [examples](https://github.com/charmbracelet/wish/tree/main/examples#readme)
- [Cobra](https://github.com/spf13/cobra) -> Library to make CLIs easier, [guide](https://github.com/spf13/cobra/blob/main/site/content/user_guide.md)
