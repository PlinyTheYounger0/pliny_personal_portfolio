# pliny_personal_portfolio
This is the website I have built to use to display my personal projects.

## Dev Setup

### Install Go

1. Download Go From the Official Website
```bash
cd ~/Downloads/
curl -fsSL https://go.dev/dl/go1.26.5.linux-amd64.tar.gz
```
If you need a more updated version naviage to [Go Downlad Page](https://go.dev/dl/) and downlad the Linux Package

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

### Install TailwindCSS via NPM 

1. Ensure NPM is Updated
```bash
node -v
```
If the version is <20 then you need to update it using the following steps:
```bash
curl -fsSL https://deb.nodesource.com/setup_22.x | sudo -E bash -
sudo apt install -y nodejs
node -v
```

2. Install TailwindCSS
```bash
cd ~/pliny_personal_portfolio/
npm install tailwindcss @tailwindcss/cli
```

3. Test TailwindCSS
```bash
npx @tailwindcss/cli -i ./static/css/input.css -o ./static/css/output.css
```
If it builds then TailwindCSS will work with the MakeFile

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
