__print_show_no_tracked() {
  printf "No projects tracked!\n"
  printf "run ptrk t to start tracking one\n"
}

__print_show_tracked() {
  printf "[TRACKING PROJECTS IN %s DIRECTORIES]\n" $(("$#" - 1))
  active="$1"
  shift
  i=0
  for arg in "$@"; do
    if [ "$active" = "$i" ]; then
      printf "* [%d] %s\n" "$i" "$arg"
    else
      printf "  [%d] %s\n" "$i" "$arg"
    fi
    i=$((i + 1))
  done
}

__print_add_track() {
  printf "[NOW TRACKING]\n"
  i=0
  for arg in "$@"; do
    printf "* %s\n" "$arg"
  done
}

__print_delete_track() {
  printf "[UNTRACKED]\n"
  printf "* %s\n" "$1"
}

__open_project() {
  cd "$1" || exit
  eval "$2" "$3"
}

__print_default() {
  printf "%s\n" "$1"
}
