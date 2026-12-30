# A single source block can appear in profiles for several test packages.
# Credit it once if any package ran it, weighting by its statement count.
BEGIN {
  required["service"] = 80
  required["repository"] = 80
}
$1 ~ /^learnloop\/internal\// {
  split($1, path, "/")
  block = $1
  packageName[block] = path[3]
  statements[block] = $2
  if ($3 > 0) hit[block] = 1
}
END {
  for (block in statements) {
    name = packageName[block]
    total[name] += statements[block]
    covered[name] += hit[block] * statements[block]
  }
  failed = 0
  for (name in required) {
    if (!total[name]) {
      print "Missing coverage for internal/" name
      failed = 1
      continue
    }
    percent = 100 * covered[name] / total[name]
    printf "internal/%s  %d/%d  %.2f%%  (min %d%%)\n", name, covered[name], total[name], percent, required[name]
    if (percent < required[name]) failed = 1
  }
  exit failed
}
