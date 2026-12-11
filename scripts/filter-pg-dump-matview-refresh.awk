# A pg_dump COPY block is data, so never interpret its lines as SQL commands.
/^COPY .* FROM stdin;$/ {
  in_copy = 1
  print
  next
}
in_copy && $0 == "\\." {
  in_copy = 0
  print
  next
}
!in_copy && /^REFRESH MATERIALIZED VIEW / {
  next
}
{
  print
}
END {
  if (in_copy) exit 1
}
