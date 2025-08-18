# dirnav setup

dirnav -log $PWD;   # log the current PWD at the start of the session

cd() {
    local OPTIND
    lopt=''
    popt=''
    iopt=0
    while getopts ILP option    # get all options
    do
        case $option in
            I) iopt=1;;         # if -I is passed in, don't log it to dirnav
            L) lopt='-L';;
            P) popt='-P';
        esac
    done

    shift $(($OPTIND - 1))
    echo "$lopt $popt $*"

    builtin cd $lopt $popt $*;

    if [[ $iopt -eq 0 ]]; then
        dirnav -log $OLDPWD;
    fi
}


prevd() {
    # TODO could contract this to just an if condition since we've set the right exit codes...
    prev=$(dirnav -prevd)
    if [[ "$prev" != "" ]]
    then
        cd -I $prev
    fi
}

nextd() {
    next=$(dirnav -nextd)
    if [[ "$next" != "" ]]
    then
        cd -I $next
    fi
}

cdh() {
    dirnav -history
}

# end dirnav setup
