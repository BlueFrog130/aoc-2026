# Turns `go test -bench -benchmem -count=N` output into a markdown table.
# Time/op is the median across runs. Vars: goversion, sha, repo, date.

function fmt_ns(v) {
  if (v < 1e3) return sprintf("%.1f ns", v)
  if (v < 1e6) return sprintf("%.2f µs", v / 1e3)
  if (v < 1e9) return sprintf("%.2f ms", v / 1e6)
  return sprintf("%.2f s", v / 1e9)
}

function median(key, k,    a, i, j, t) {
  for (i = 1; i <= k; i++) a[i] = ns[key, i] + 0
  for (i = 2; i <= k; i++) {
    t = a[i]
    for (j = i - 1; j >= 1 && a[j] > t; j--) a[j + 1] = a[j]
    a[j + 1] = t
  }
  return (k % 2) ? a[(k + 1) / 2] : (a[k / 2] + a[k / 2 + 1]) / 2
}

/^cpu:/ { sub(/^cpu: */, ""); sub(/ +$/, ""); cpu = $0; next }
/^pkg:/ { pkg = $2; sub(/.*\//, "", pkg); next }
/^Benchmark/ {
  name = $1; sub(/^Benchmark/, "", name); sub(/-[0-9]+$/, "", name)
  key = pkg SUBSEP name
  if (!(key in cnt)) order[++n] = key
  c = ++cnt[key]
  for (i = 3; i < NF; i++) {
    if ($(i + 1) == "ns/op") ns[key, c] = $i
    else if ($(i + 1) == "B/op") bop[key] = $i
    else if ($(i + 1) == "allocs/op") al[key] = $i
  }
}

END {
  print "| Day | Benchmark | Time/op (median) | B/op | Allocs/op |"
  print "|-----|-----------|-----------------:|-----:|----------:|"
  for (i = 1; i <= n; i++) {
    split(order[i], p, SUBSEP)
    printf "| %s | %s | %s | %s | %s |\n", p[1], p[2], fmt_ns(median(order[i], cnt[order[i]])), bop[order[i]], al[order[i]]
  }
  print ""
  short = substr(sha, 1, 7)
  printf "<sub>GitHub Actions `ubuntu-latest` · %s · %s · median of %d runs · [`%s`](https://github.com/%s/commit/%s) · %s</sub>\n", cpu, goversion, cnt[order[1]], short, repo, sha, date
}
