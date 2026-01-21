# GUIDE OF SIMPP LIBRARY

## Features
1. Exception Handling for handle and modify error system to set error message in user will be friendly and capture and log.
2. Validator for decode and validate request from client

## Persiapan Generate Token Github
### Cek dulu apakah sudah ada SSH key di Device Anda
```
ls -la ~/.ssh/
```

### Jika belum ada SSH key:
```
ssh-keygen -t ed25519 -C "emailkamu@gmail.com"
```
>Enter 3x (biarkan passphrase kosong)

### Copy public key 
```
cat ~/.ssh/id_ed25519.pub | pbcopy  # Mac
```
#### atau
```
cat ~/.ssh/id_ed25519.pub | xclip -sel clip  # Linux
```
#### atau
```
notepad ~/.ssh/id_ed25519.pub  # Windows (buka manual)
```

> Paste ke GitHub Settings → SSH and GPG keys

### Test
```
ssh -T git@github.com
```
> Harus keluar: "Hi username! You've successfully authenticated"


## Instalasi
### Mac
#### 1. Pastikan sudah setup SSH dan GOPRIVATE
```
ssh -T git@github.com  # Harus sukses
```

#### 2. Set GOPRIVATE di environment
> Temporer :
```
export GOPRIVATE=github.com/dev-digitalproject
export GOSUMDB=off
```

> Atau permanent untuk Mac:
```
echo 'export GOPRIVATE="github.com/dev-digitalproject"' >> ~/.zshrc
echo 'export GOSUMDB=off' >> ~/.zshrc
source ~/.zshrc
```

#### 3. Git config untuk SSH
```
git config --global url."git@github.com:".insteadOf "https://github.com/"
```

#### 4. Instalasi
> Dengan go get
```
go get github.com/dev-digitalproject/go-simpp-library
```
> Atau manual di go.mod
```
echo 'require github.com/dev-digitalproject/go-simpp-library v0.0.1' >> go.mod
go mod tidy
```

## Windows

> Run PowerShell as Administrator
#### 1. Set environment variables PERMANEN
```
[Environment]::SetEnvironmentVariable("GOPRIVATE", "github.com/dev-digitalproject", "User")
[Environment]::SetEnvironmentVariable("GOSUMDB", "off", "User")
```

#### 2. Set git config untuk pakai SSH
```
git config --global url."git@github.com:".insteadOf "https://github.com/"
```

> RESTART PowerShell

#### 4. Cek apakah sudah terset
```
echo $env:GOPRIVATE
echo $env:GOSUMDB
```

#### 5. Install library
```
go get github.com/dev-digitalproject/go-simpp-library
```

### Linux
#### 1. Export environment variables (tambahkan ke .bashrc)
```
echo '' >> ~/.bashrc
echo '# Go Private Repositories' >> ~/.bashrc
echo 'export GOPRIVATE="github.com/dev-digitalproject"' >> ~/.bashrc
echo 'export GOSUMDB="off"' >> ~/.bashrc
```

#### 2. Reload bash configuration
```
source ~/.bashrc
```
#### atau
```
. ~/.bashrc
```

#### 3. Set git config untuk SSH
```
git config --global url."git@github.com:".insteadOf "https://github.com/"
```

#### 4. Install library
```
go get github.com/dev-digitalproject/go-simpp-library
```