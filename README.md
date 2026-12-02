# pliny_personal_portfolio
This is the website I have built to use to display my personal projects.

## Dev Setup

There is a devcontainer built in for VS Code Users. If you want it built on your own machine, follow the instructions below.

### Install Go

1. Download Go From the Official Website
```bash
cd ~/Downloads/
curl -fsSL https://go.dev/dl/go1.26.5.linux-amd64.tar.gz
```
If you need a more updated version naviage to [Go Download Page](https://go.dev/dl/) and downlad the Linux Package

2. Unzip the Downloaded Tarball
```bash
sudo tar -C /usr/local/ -xzf go1.26.5.linux-amd64.tar.gz
```
If you download a more updated version replace go1.26.5.linux-amd64.tar.gz with the downloaded filename

3. Add Go to Your Profile
```bash
nvim $HOME/.profile
```
Add the following lines at the bottom of the file
```bash
export PATH=$PATH:/usr/local/go/bin
export PATH="$PATH:$(go env GOPATH)/bin"
```

4. Restart your Computer
A restart is required for the PATH change to effect the system

5. Test Go
```bash
go version
```
Ensure that the correct version is displayed

### Install Air via Go

1. Navigate to the Air Github Repo
Go to the [Air Github Repo](https://github.com/air-verse/air#via-go-install-recommended)

2. Follow the instructions in the README
Be sure to install it as a tool becuase the MakeFile script activates it as a tool
If you decide to install it on your system just remove the "go tool" portion in dev_tmux.sh

### Install Templ via Go

1. Naviage to the Templ Installation Page
Go to the [Templ Installation Page](https:/templ.guide/quick-start/installation)

2. Follow the Instructions on the Page
Be sure to install it as a tool becuase the MakeFile script activates it as a tool
If you decide to install it on your system just remove the "go tool" portion in dev_tmux.sh

### Install TailwindCSS

1. Download the Standalone CLI from the [latest release](https://github.com/tailwindlabs/tailwindcss/releases/tag/v4.3.5) and make it executable
```bash
# Replace tailwindcss-linux-x64 with the verison you need.
sudo curl -fsSL -o /usr/local/bin/tailwindcss https://github.com/tailwindlabs/tailwindcss/releases/latest/download/tailwindcss-linux-x64
chmod +x tailwindcss-linux-x64
```

2. Test the installation
```bash
./static/tailwindcss --version
```