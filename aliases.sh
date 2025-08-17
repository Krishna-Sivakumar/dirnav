prevd() {
    prev=$(dirnav -prevd)
    if [[ "$prev" != "" ]]
    then
        cdd $prev
    fi
}

nextd() {
    next=$(dirnav -nextd)
    if [[ "$next" != "" ]]
    then
        cdd $next
    fi
}

cdd() {
    dirnav -log $1
    cd $1
}
