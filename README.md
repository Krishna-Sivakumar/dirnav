# dirnav

### Implements prevd and nextd for POSIX shells

This is a clone of the prevd and nextd commands from the fish shell.

## Usage

Use `cdd` to navigate around. Use `prevd` to go back to the last folder visited, and use `nextd` to rollback `prevd`.

###### Example:
```shell
cdd ~/Documents/
cdd ~/Downloads/
prevd               # You end up at ~/Documents
nextd               # You again end up at ~/Downloads
```

## Installation:

```shell
git clone https://github.com/Krishna-Sivakumar/dirnav.git
cd dirnav
go build
cp dirnav /usr/bin/
cat aliases.sh >> ~./bashrc # (or whatever other shell configuration file you use)
```

