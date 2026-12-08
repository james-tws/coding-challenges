# Oracle: independent reference implementation

Written from the brief (`../../README.md`, sections 2.1 to 2.8), the example data and
`examples/worked-examples.json` only. It never looked at the main engine. It exists to be
diffed line by line against the main engine.

## Run

```sh
cd jameslu
python3 -I oracle/quote.py ../data      < orders.jsonl > quotes.jsonl
python3 -I oracle/quote.py ../load/data < orders.jsonl > quotes.jsonl
python3 -I oracle/check_examples.py      # 22 worked examples, a fresh process per block
```

Python 3.9, standard library only. JSON is parsed with `parse_float=Decimal`, so every
value is an exact integer and no float is used. The clock is never read. Speed is about
2.7 s for 200k synthetic orders, so 1M should take roughly 15 s.

Result: **22/22** worked-example lines match, comparing every field, its JSON type and the
key order.

## Ambiguities resolved (most literal reading unless stated)

1. **Spaces (2.2 step 2).** "Trim" and "every run of spaces" apply to any Unicode
   whitespace (`str.split()`), not only U+0020.
2. **Case (2.2 step 3).** `str.lower()` after NFC, then NFC again. `casefold()` is not used.
3. **Prefix (2.2 step 4).** A prefix is dropped only when `.`, ` `, `. ` or ` .` follows it.
   Those characters are removed and the rest is trimmed. A bare prefix with nothing after
   it (for example "Quận") is not a prefix. Because a prefix must be followed by a dot or a
   space, the order of the list does not matter ("Q" can never take "Quận"). At most one
   prefix is dropped ("TP. Q. 1" → "q. 1").
4. **Which names are normalised (2.2).** Every name is normalised the same way: provinces,
   districts, wards, region names, capacity hub keys, road ends and mapping columns.
5. **Volume divisor 5 (2.2 step 2).** Hardcoded. It is part of the formula in the brief and
   does not appear in any data file.
6. **Whole number (2.7).** A JSON integer, or a JSON number with an exponent or fraction
   whose value is integral (`1500.0`, `1.5e3`, `1e3`). Not whole: `true`/`false`, strings,
   `null`, a missing key and non-integral values. `-0` is whole but not positive.
7. **Missing district (2.2 step 5, 2.4.1).** A district counts as missing when it is
   absent, `null`, not a string, or empty or whitespace only. The same test decides old
   format against new format from the merger date.
8. **Dimensions (2.7).** A dimension is "given" when its key is present and not `null`. If
   all three are null or absent, there are no dimensions. If any one is given, all three
   must be positive whole numbers.
9. **Duplicates (2.8.1).** This check runs before everything else, including
   NO_PRICE_BOARD. The `order_id` must match exactly as a string, with no normalisation. A
   duplicate prints the first line (quoted or rejected) with `duplicate: true` and books no
   capacity.
10. **Order of the mapping checks (2.4.5).** The whole `from` address is checked first,
    in whichever format it uses, then `to`. So a bad new-format `from` gives
    UNKNOWN_NEW_ADDRESS even if `to` would give UNKNOWN_WARD, and the other way round.
11. **Old format after the merger (2.4.4).** The (province, district, ward) triple must be a
    row of the mapping on the *old* columns. A new province with an old district and ward
    is UNKNOWN_WARD. An old-format address with no ward is UNKNOWN_WARD.
12. **New format (2.4.1).** The (province, ward) pair must match (new_province, new_ward). A
    missing ward gives UNKNOWN_NEW_ADDRESS. The province must still pass UNKNOWN_PROVINCE
    first.
13. **Lane after the merger (2.4.2).** It compares new provinces, their regions from
    `regions.json`, and new wards. Before the merger it compares provinces, regions and
    normalised district names, and ignores the ward.
14. **Motorbike hub on a day (2.4.6).** Before the merger date it is the origin province.
    From the merger date it is the `new_province` of that old province in the mapping, or
    the province itself if no mapping row names it. For an order dated after the merger,
    the origin is already the new province.
15. **Truck hub (2.3.1, 2.4.6).** The region of the origin province: the old province for an
    order dated before the merger (even if it slips), the new province otherwise. The brief
    says truck hubs do not change.
16. **TOO_HEAVY (2.3.4).** Chargeable grams are compared with `kg_per_day × 1000` of the hub
    on the order date, for the vehicle the order really uses (after the distance rule). A
    hub missing from the board counts as capacity 0, which gives TOO_HEAVY. That breaks the
    2.1 promise, so it should not happen.
17. **Pickup search (2.3.2).** The search walks day by day from the order date. On each day
    it looks up that day's hub (rule 14) and that day's capacity board. Bookings are kept
    per (vehicle, hub, day) and use `<=` capacity.
18. **Same depot (2.5.2 against 2.5.3).** The same depot is 0 km even when that depot is not
    in `roads.json`. "No route to any *other* depot" is read as leaving that case alone. For
    example, Phú Quốc (An Giang, new format) to Dương Đông, Phú Quốc, Kiên Giang (old
    format) is 0 km.
19. **Depot of an old-format address after the merger (2.5.1).** The old province as given.
20. **Transit days (2.3.3, 2.5.4).** They always come from the lane, never from the vehicle.
    Worked examples 0019 and 0020 confirm this.
21. **Extra days (2.5.5).** `distance_km // extra_day_km` days are added to the promised date
    only. The pickup is not moved.
22. **Rule dates.** The merger applies when `created_at >= mapping.effective_from`. The
    distance rule applies when `created_at >= roads.effective_from`. Both are read from
    data, and the merger date is the earliest `effective_from` in the CSV. The code still
    works if the roads date came first, because the depot before the merger is the province.
23. **Boards (2.1).** Fuel and capacity boards are sorted by `effective_from`. One lookup
    finds the latest board on or before the date: the order date for fuel, the day for
    capacity.
24. **Surcharge steps (2.2 step 3).** `(price − ref) // 1000` when `price > ref`, otherwise 0.
    The percent is `min(steps × step%, cap%)`, and the surcharge is `base × percent // 100`.
25. **Numbers in data.** Road km, fees and capacities must be whole numbers. The oracle stops
    with an error otherwise. `distance_km` is printed as a JSON integer.
26. **Blank lines (2.7).** Whitespace-only input lines are skipped and print nothing.

## Things in the brief or data that look contradictory or thin

- 2.1 promises that "orders only use hubs that are in the file". But the example mapping
  sends Kiên Giang to An Giang, and neither capacity board has an An Giang hub. A
  motorbike order out of An Giang (for example an order within An Giang after the roads
  date, at 0 km) has no hub. Worked example 0022 avoids this only because it ends in
  NO_ROUTE. The oracle gives TOO_HEAVY (capacity 0).
- 2.1 says to look up capacity "with the pickup day". 2.3.4 says TOO_HEAVY uses the
  capacity "on the order date". These agree only because the first candidate pickup day is
  the order date. The oracle uses the order date for TOO_HEAVY and each candidate day for
  booking.
- 2.5.2 ("the same depot is 0 km") and 2.5.3 ("a depot not in roads.json has no route") pull
  against each other when both ends are the same unlisted depot. See item 18.
- 2.2 says "Hyphenated names never appear in the input", yet `provinces.json` has "Bà Rịa -
  Vũng Tàu". No special handling: with normal spacing it normalises and matches as is.
