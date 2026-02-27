oo() {
  cmd="$*"
  output=$(eval "$cmd" 2>&1)
  code=$?

  printf "%s\n" "$output"
  printf "%s" "$output" | oops hook log -shell bash -cmd "$cmd" -cwd "$PWD" -exit "$code" -out -

  return $code
}
