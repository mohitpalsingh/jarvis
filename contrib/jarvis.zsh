#compdef jarvis

# jarvis zsh completions — install via:
#   mkdir -p ~/.zsh/completions && cp contrib/jarvis.zsh ~/.zsh/completions/_jarvis
#   fpath=(~/.zsh/completions $fpath) && autoload -Uz compinit && compinit

_jarvis() {
  local -a commands
  commands=(
    'how:daily briefing (natural language also works)'
    'day:single-scroll daily view'
    'what now:next best action'
    'review:graded session over due items'
    'cram:drill items decaying before an event'
    'event:register/manage dated events'
    'add:add a tracked item'
    'done:complete an action item'
    'grade:grade a spaced item directly'
    'note:capture to inbox'
    'inbox:list captures'
    'promote:turn a capture into a card'
    'find:search everything'
    'remember:everything about a topic'
    'hunt:application pipeline'
    'funnel:pipeline analytics and trends'
    'sync:pull gmail into pipeline'
    'cal:calendar events view/import'
    'metrics:codeforces/github/leetcode stats'
    'tune:retention analysis'
    'optimize:fit FSRS weights to your history'
    'rebalance:distribute due load across days'
    'week:weekly report'
    'stats:local counts overview'
    'scoreboard:progress aggregates'
    'doctor:health check (--deep for integrity)'
    'export:snapshot data dir (--age to encrypt)'
    'import:restore an export'
    'seed:populate starter items (--pack=)'
  )
  if (( CURRENT == 2 )); then
    _describe -t commands 'jarvis command' commands
  else
    case "$words[2]" in
      seed)
        _values 'pack' '--pack=personal' '--pack=faang-dsa' '--pack=systems' '--force'
        ;;
      export)
        _arguments '1:path:_files -g "*.tar.gz"' '--age[encrypt for recipient]:recipient: '
        ;;
      import)
        _arguments '1:archive:_files -g "*.tar.gz*"' '--identity[age identity]:identity file:_files'
        ;;
      doctor)
        _values 'flag' '--deep'
        ;;
      event)
        _describe 'sub' '(add list done)'
        ;;
    esac
  fi
}

_jarvis "$@"
