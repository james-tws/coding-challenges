#!/usr/bin/env python3
"""Writes testdata/ds-*/scenarios.json in the format of examples/worked-examples.json.

Every expected value below was worked out by hand from the brief and the data
set's own files; the working is in the comment next to each line. Nothing here
runs the engine. Run from anywhere:  python3 -I testdata/build_scenarios.py

Shorthands in the comments: ceil(x/b) is the number of started extra blocks,
"n steps" is floor((price - reference) / 1000), and the total is rounded half up
to 1,000 VND.
"""
import json
import os

HERE = os.path.dirname(os.path.abspath(__file__))


def old(ward, district, province):
    return {"ward": ward, "district": district, "province": province}


def new(ward, province):
    return {"ward": ward, "province": province}


def order(oid, day, weight, frm, to, **dims):
    o = {"order_id": oid, "created_at": day, "weight_g": weight, "from": frm, "to": to}
    o.update(dims)
    return o


def quoted(oid, lane, chargeable, base, surcharge, total, km, pickup, promised):
    return {
        "order_id": oid, "status": "quoted", "lane": lane, "chargeable_g": chargeable,
        "base": base, "surcharge": surcharge, "total": total, "distance_km": km,
        "pickup_date": pickup, "promised_date": promised, "duplicate": False, "reason": None,
    }


def rejected(oid, reason):
    return {
        "order_id": oid, "status": "rejected", "lane": None, "chargeable_g": None,
        "base": None, "surcharge": None, "total": None, "distance_km": None,
        "pickup_date": None, "promised_date": None, "duplicate": False, "reason": reason,
    }


def block(name, pairs):
    return {"name": name, "orders": [p[0] for p in pairs], "expected": [p[1] for p in pairs]}


# Frequent addresses.
PHU_CUONG = old("Phú Cường", "Thủ Dầu Một", "Bình Dương")
BEN_NGHE = old("Bến Nghé", "Quận 1", "Hồ Chí Minh")
BEN_THANH = old("Bến Thành", "Quận 1", "Hồ Chí Minh")
QUANG_VINH = old("Quang Vinh", "Biên Hòa", "Đồng Nai")
HANG_BAC = old("Hàng Bạc", "Hoàn Kiếm", "Hà Nội")
HANG_DAO = old("Hàng Đào", "Hoàn Kiếm", "Hà Nội")


# DS-A: merger 2025-08-15, roads 2025-08-10 (before the merger), fuel boards
# 05-10 (petrol 22000, diesel 21000), 08-01 (23999, 19999), 10-01 (30000, 25000),
# listed out of date order in the file. Fees: first 2000 g, extra 1000 g;
# LOCAL 10000/2000 t0, SAME_PROVINCE 20000/3000 t1, SAME_REGION 40000/7000 t3,
# CROSS_REGION 50000/9000 t5; petrol ref 21000, diesel ref 20000; 2 % per step,
# cap 10 %. Roads: BD-HCM 30, HCM-ĐN 45, ĐN-BD 10, HCM-HN 1700; motorbike up to
# 40 km, one extra day per full 300 km. Capacity 05-01: HCM 50, BD 30, ĐN 30,
# HN 40; 08-15: HCM 80, ĐN 30, HN 40 (BD retired); trucks 100.
def ds_a():
    b = []
    # Before the first fuel board.
    b.append(block("a-no-price-board-day-before", [
        (order("a01", "2025-05-09", 2500, PHU_CUONG, BEN_NGHE), rejected("a01", "NO_PRICE_BOARD")),
    ]))
    # SAME_REGION truck (no distance rule yet). 2500 g: 40000 + ceil(500/1000)=1 x 7000 = 47000.
    # Diesel 21000: 1 step, 2 % = 940; 47940 -> 48000. Transit 3.
    b.append(block("a-first-fuel-board-day", [
        (order("a02", "2025-05-10", 2500, PHU_CUONG, BEN_NGHE),
         quoted("a02", "SAME_REGION", 2500, 47000, 940, 48000, None, "2025-05-10", "2025-05-13")),
    ]))
    b.append(block("a-day-before-second-fuel-board", [
        (order("a03", "2025-07-31", 2500, PHU_CUONG, BEN_NGHE),
         quoted("a03", "SAME_REGION", 2500, 47000, 940, 48000, None, "2025-07-31", "2025-08-03")),
    ]))
    # Diesel 19999 is below 20000: no surcharge.
    b.append(block("a-second-fuel-board-day", [
        (order("a04", "2025-08-01", 2500, PHU_CUONG, BEN_NGHE),
         quoted("a04", "SAME_REGION", 2500, 47000, 0, 47000, None, "2025-08-01", "2025-08-04")),
    ]))
    # BD -> ĐN, day before the roads: truck, 40000, diesel 19999 none.
    b.append(block("a-day-before-roads", [
        (order("a05", "2025-08-09", 1000, PHU_CUONG, QUANG_VINH),
         quoted("a05", "SAME_REGION", 1000, 40000, 0, 40000, None, "2025-08-09", "2025-08-12")),
    ]))
    # Roads day, still before the merger: depots BD-ĐN 10 km -> motorbike.
    # Petrol 23999: 2 steps, 4 % of 40000 = 1600; 41600 -> 42000. 3 + 0 extra days.
    b.append(block("a-roads-day-before-merger", [
        (order("a06", "2025-08-10", 1000, PHU_CUONG, QUANG_VINH),
         quoted("a06", "SAME_REGION", 1000, 40000, 1600, 42000, 10, "2025-08-10", "2025-08-13")),
    ]))
    # ĐN -> HCM: direct 45, through BD 10 + 30 = 40 = motorbike limit -> motorbike.
    b.append(block("a-route-not-direct-at-motorbike-limit", [
        (order("a07", "2025-08-14", 1000, QUANG_VINH, BEN_NGHE),
         quoted("a07", "SAME_REGION", 1000, 40000, 1600, 42000, 40, "2025-08-14", "2025-08-17")),
    ]))
    # Merger day: BD/TDM/Phú Cường -> HCM/Thủ Dầu Một, Bến Nghé -> HCM/Sài Gòn:
    # SAME_PROVINCE. 3000 g: 20000 + 1 x 3000 = 23000. 30 km motorbike, petrol 4 % = 920;
    # 23920 -> 24000. Transit 1.
    b.append(block("a-merger-day-old-format", [
        (order("a08", "2025-08-15", 3000, PHU_CUONG, BEN_NGHE),
         quoted("a08", "SAME_PROVINCE", 3000, 23000, 920, 24000, 30, "2025-08-15", "2025-08-16")),
    ]))
    # The same places in the new format: depot of Thủ Dầu Một is Bình Dương. Same quote.
    b.append(block("a-merger-day-new-format", [
        (order("a09", "2025-08-15", 3000, new("Thủ Dầu Một", "Hồ Chí Minh"), new("Sài Gòn", "Hồ Chí Minh")),
         quoted("a09", "SAME_PROVINCE", 3000, 23000, 920, 24000, 30, "2025-08-15", "2025-08-16")),
    ]))
    # HN -> HCM: CROSS_REGION 50000 (2000 g is the first block). 1700 km truck,
    # diesel 19999 none. Transit 5 + floor(1700/300) = 5 -> 10 days.
    b.append(block("a-long-route-extra-days", [
        (order("a10", "2025-08-15", 2000, HANG_BAC, BEN_THANH),
         quoted("a10", "CROSS_REGION", 2000, 50000, 0, 50000, 1700, "2025-08-15", "2025-08-25")),
    ]))
    # Third fuel board: diesel 25000, 5 steps = 10 % = the cap: 5000; 55000.
    b.append(block("a-third-fuel-board-at-cap", [
        (order("a11", "2025-10-01", 2000, HANG_BAC, BEN_THANH),
         quoted("a11", "CROSS_REGION", 2000, 50000, 5000, 55000, 1700, "2025-10-01", "2025-10-11")),
    ]))
    # Petrol 30000: 9 steps = 18 %, capped at 10 % of 23000 = 2300; 25300 -> 25000.
    b.append(block("a-third-fuel-board-over-cap", [
        (order("a12", "2025-10-01", 3000, PHU_CUONG, BEN_NGHE),
         quoted("a12", "SAME_PROVINCE", 3000, 23000, 2300, 25000, 30, "2025-10-01", "2025-10-02")),
    ]))
    # Slip past the merger. BD hub 30 kg on 08-14; HCM hub 80 kg from 08-15.
    # a13/a14 (08-14, BD -> HCM, 20000 g): SAME_REGION, 40000 + 18 x 7000 = 166000,
    #   motorbike 30 km, petrol 4 % = 6640; 172640 -> 173000; transit 3.
    #   a13 takes 20 kg of BD on 08-14; a14 does not fit (10 kg left) and slips to
    #   08-15, where its hub is HCM. Its price stays.
    # a15 (08-15, old format, 20000 g): SAME_PROVINCE 20000 + 18 x 3000 = 74000,
    #   4 % = 2960; 76960 -> 77000; HCM has 60 kg left on 08-15.
    # a16 (08-15, HCM -> BD, 40000 g): SAME_PROVINCE 20000 + 38 x 3000 = 134000,
    #   4 % = 5360; 139360 -> 139000; HCM has exactly 40 kg left: fills the day.
    # a17 (08-15, 1000 g): 20000, 4 % = 800; 20800 -> 21000; HCM full on 08-15 -> 08-16.
    b.append(block("a-slip-past-merger-into-new-hub", [
        (order("a13", "2025-08-14", 20000, PHU_CUONG, BEN_NGHE),
         quoted("a13", "SAME_REGION", 20000, 166000, 6640, 173000, 30, "2025-08-14", "2025-08-17")),
        (order("a14", "2025-08-14", 20000, PHU_CUONG, BEN_NGHE),
         quoted("a14", "SAME_REGION", 20000, 166000, 6640, 173000, 30, "2025-08-15", "2025-08-18")),
        (order("a15", "2025-08-15", 20000, PHU_CUONG, BEN_NGHE),
         quoted("a15", "SAME_PROVINCE", 20000, 74000, 2960, 77000, 30, "2025-08-15", "2025-08-16")),
        (order("a16", "2025-08-15", 40000, BEN_NGHE, PHU_CUONG),
         quoted("a16", "SAME_PROVINCE", 40000, 134000, 5360, 139000, 30, "2025-08-15", "2025-08-16")),
        (order("a17", "2025-08-15", 1000, PHU_CUONG, BEN_NGHE),
         quoted("a17", "SAME_PROVINCE", 1000, 20000, 800, 21000, 30, "2025-08-16", "2025-08-17")),
    ]))
    # TOO_HEAVY on the order date's hub (BD 30 kg), although HCM has 80 kg from 08-15.
    b.append(block("a-too-heavy-day-before-merger", [
        (order("a18", "2025-08-14", 31000, PHU_CUONG, BEN_NGHE), rejected("a18", "TOO_HEAVY")),
    ]))
    # A ward missing from the mapping: not used before the merger, UNKNOWN_WARD from it.
    tan_dinh = old("Tân Định", "Quận 1", "Hồ Chí Minh")
    b.append(block("a-unknown-ward-day-before-merger", [
        (order("a19", "2025-08-14", 1000, PHU_CUONG, tan_dinh),
         quoted("a19", "SAME_REGION", 1000, 40000, 1600, 42000, 30, "2025-08-14", "2025-08-17")),
    ]))
    b.append(block("a-unknown-ward-merger-day", [
        (order("a20", "2025-08-15", 1000, PHU_CUONG, tan_dinh), rejected("a20", "UNKNOWN_WARD")),
    ]))
    b.append(block("a-new-format-day-before-merger", [
        (order("a21", "2025-08-14", 1000, new("Thủ Dầu Một", "Hồ Chí Minh"), new("Sài Gòn", "Hồ Chí Minh")),
         rejected("a21", "MISSING_DISTRICT")),
    ]))
    return b


# DS-B: the example dates, other fees. First 500 g, extra 250 g;
# LOCAL 12000/1500 t0, SAME_PROVINCE 18000/2500 t2, SAME_REGION 27000/3500 t1,
# CROSS_REGION 33000/4500 t4; petrol ref 19000, diesel ref 17000; 4 % per step,
# cap 5 %. Example fuel: 06-26 petrol 21507 diesel 19707 (both 2 steps -> 8 %,
# capped 5 %); 07-03 petrol 19906 (0 steps) diesel 18408 (1 step, 4 %);
# 08-28 diesel 20480 (3 steps, capped 5 %).
def ds_b():
    tan_phong = old("Tân Phong", "Quận 7", "Hồ Chí Minh")
    ben_thanh_q1 = old("Bến Thành", "Q.1", "TP Hồ Chí Minh")
    return [
        # 1500 g: 27000 + ceil(1000/250)=4 x 3500 = 41000; 5 % = 2050; 43050 -> 43000.
        block("b-cap-below-one-step-pair", [
            (order("b01", "2025-06-30", 1500, PHU_CUONG, BEN_NGHE),
             quoted("b01", "SAME_REGION", 1500, 41000, 2050, 43000, None, "2025-06-30", "2025-07-01")),
        ]),
        # Volume 10x10x13 = 1300 / 5 = 260 < 800. 12000 + ceil(300/250)=2 x 1500 = 15000;
        # 5 % = 750; 15750 -> 16000.
        block("b-local-weight-beats-volume", [
            (order("b02", "2025-06-30", 800, BEN_NGHE, ben_thanh_q1, length_cm=10, width_cm=10, height_cm=13),
             quoted("b02", "LOCAL", 800, 15000, 750, 16000, None, "2025-06-30", "2025-06-30")),
        ]),
        # Volume 7x7x11 = 539 / 5 = 107.8 -> 108. 12000; 5 % = 600; 12600 -> 13000.
        block("b-volume-rounds-up", [
            (order("b03", "2025-06-30", 100, BEN_NGHE, ben_thanh_q1, length_cm=7, width_cm=7, height_cm=11),
             quoted("b03", "LOCAL", 108, 12000, 600, 13000, None, "2025-06-30", "2025-06-30")),
        ]),
        # Volume 30x20x10 = 6000 / 5 = 1200 > 400: 12000 + ceil(700/250)=3 x 1500 = 16500;
        # 5 % = 825; 17325 -> 17000.
        block("b-volume-beats-weight", [
            (order("b04", "2025-06-30", 400, BEN_NGHE, ben_thanh_q1, length_cm=30, width_cm=20, height_cm=10),
             quoted("b04", "LOCAL", 1200, 16500, 825, 17000, None, "2025-06-30", "2025-06-30")),
        ]),
        # 500 g is the first block: 12000, 600, 13000. 501 g starts one extra block:
        # 13500; 5 % = 675; 14175 -> 14000.
        block("b-first-block-boundary", [
            (order("b05", "2025-06-30", 500, BEN_NGHE, ben_thanh_q1),
             quoted("b05", "LOCAL", 500, 12000, 600, 13000, None, "2025-06-30", "2025-06-30")),
            (order("b06", "2025-06-30", 501, BEN_NGHE, ben_thanh_q1),
             quoted("b06", "LOCAL", 501, 13500, 675, 14000, None, "2025-06-30", "2025-06-30")),
        ]),
        # 07-03, after the merger: Sài Gòn -> Tân Hưng, SAME_PROVINCE. 750 g:
        # 18000 + 1 x 2500 = 20500; petrol 19906 is 906 above: 0 steps;
        # 20500 rounds half up to 21000. Transit 2.
        block("b-total-half-up", [
            (order("b07", "2025-07-03", 750, BEN_NGHE, tan_phong),
             quoted("b07", "SAME_PROVINCE", 750, 20500, 0, 21000, None, "2025-07-03", "2025-07-05")),
        ]),
        # 07-03 HN -> HCM: CROSS_REGION 33000 + ceil(500/250)=2 x 4500 = 42000;
        # diesel 18408: 1 step, 4 % = 1680; 43680 -> 44000. Transit 4.
        block("b-one-step-below-cap", [
            (order("b08", "2025-07-03", 1000, HANG_BAC, BEN_NGHE),
             quoted("b08", "CROSS_REGION", 1000, 42000, 1680, 44000, None, "2025-07-03", "2025-07-07")),
        ]),
        # 09-08: route HN -> HCM is 1630 km (see the example roads), truck;
        # diesel 20480: 3 steps, capped 5 % = 2100; 44100 -> 44000.
        # Transit 4 + floor(1630/500) = 3 -> 7 days.
        block("b-distance-rule-other-transit", [
            (order("b09", "2025-09-08", 1000, HANG_BAC, BEN_NGHE),
             quoted("b09", "CROSS_REGION", 1000, 42000, 2100, 44000, 1630, "2025-09-08", "2025-09-15")),
        ]),
    ]


# DS-C: the example data, other capacity. Motorbike kg: 06-01 HCM 10, BD 5;
# 06-28 HCM 12, BD 6; 07-01 HCM 15 (BD retired); 07-03 HCM 20. Truck Nam 20.
# Example fees: SAME_PROVINCE 22000 + 4000 per started 500 g over 1000 g, t1;
# CROSS_REGION 38000 + 6000, t3. Fuel 06-26: petrol 21507 (1 step, 3 %),
# diesel 19707 (1 step, 3 %); 07-03 petrol 19906 (none).
def ds_c():
    di_an = old("Dĩ An", "Dĩ An", "Bình Dương")
    return [
        block("c-capacity-board-of-the-pickup-day", [
            # 5000 g: BD 5 kg on 06-27, fills it. 22000 + 8 x 4000 = 54000; 3 % = 1620; 55620 -> 56000.
            (order("c01", "2025-06-27", 5000, PHU_CUONG, di_an),
             quoted("c01", "SAME_PROVINCE", 5000, 54000, 1620, 56000, None, "2025-06-27", "2025-06-28")),
            # 3000 g: 06-28 board gives BD 6 kg. 22000 + 4 x 4000 = 38000; 1140; 39140 -> 39000.
            (order("c02", "2025-06-27", 3000, PHU_CUONG, di_an),
             quoted("c02", "SAME_PROVINCE", 3000, 38000, 1140, 39000, None, "2025-06-28", "2025-06-29")),
            # 3000 g fills 06-28 exactly (only with the 06-28 board).
            (order("c03", "2025-06-27", 3000, PHU_CUONG, di_an),
             quoted("c03", "SAME_PROVINCE", 3000, 38000, 1140, 39000, None, "2025-06-28", "2025-06-29")),
            # 6000 g > 5 kg of BD on the order date: TOO_HEAVY, although later days have 6 kg.
            (order("c04", "2025-06-27", 6000, PHU_CUONG, di_an), rejected("c04", "TOO_HEAVY")),
            # 1000 g: 06-27 and 06-28 full -> 06-29. 22000; 660; 22660 -> 23000.
            (order("c05", "2025-06-27", 1000, PHU_CUONG, di_an),
             quoted("c05", "SAME_PROVINCE", 1000, 22000, 660, 23000, None, "2025-06-29", "2025-06-30")),
            # 6000 g dated 06-28 (6 kg): 06-29 has 5 kg left -> 06-30.
            # 22000 + 10 x 4000 = 62000; 1860; 63860 -> 64000.
            (order("c06", "2025-06-28", 6000, PHU_CUONG, di_an),
             quoted("c06", "SAME_PROVINCE", 6000, 62000, 1860, 64000, None, "2025-06-30", "2025-07-01")),
            # 4000 g: 06-29 has 5 kg left. 22000 + 6 x 4000 = 46000; 1380; 47380 -> 47000.
            (order("c07", "2025-06-28", 4000, PHU_CUONG, di_an),
             quoted("c07", "SAME_PROVINCE", 4000, 46000, 1380, 47000, None, "2025-06-29", "2025-06-30")),
            # 2000 g: 06-29 has 1 kg, 06-30 none; 07-01 the hub is HCM (15 kg, empty).
            # Price of 06-28 stays: 22000 + 2 x 4000 = 30000; 900; 30900 -> 31000.
            (order("c08", "2025-06-28", 2000, PHU_CUONG, di_an),
             quoted("c08", "SAME_PROVINCE", 2000, 30000, 900, 31000, None, "2025-07-01", "2025-07-02")),
            # 07-01 Sài Gòn -> Bến Thành: SAME_PROVINCE. 13000 g fills HCM's 13 kg left.
            # 22000 + 24 x 4000 = 118000; fuel board 06-26: 3 % = 3540; 121540 -> 122000.
            (order("c09", "2025-07-01", 13000, BEN_NGHE, BEN_THANH),
             quoted("c09", "SAME_PROVINCE", 13000, 118000, 3540, 122000, None, "2025-07-01", "2025-07-02")),
            # 1000 g: HCM full on 07-01 -> 07-02. 22000; 660; 23000.
            (order("c10", "2025-07-01", 1000, BEN_NGHE, BEN_THANH),
             quoted("c10", "SAME_PROVINCE", 1000, 22000, 660, 23000, None, "2025-07-02", "2025-07-03")),
            # 07-02, BD address now in the HCM hub (15 kg): 16000 g is TOO_HEAVY.
            (order("c11", "2025-07-02", 16000, PHU_CUONG, BEN_NGHE), rejected("c11", "TOO_HEAVY")),
            # 07-03: HCM 20 kg. 22000 + 30 x 4000 = 142000; petrol 19906: none.
            (order("c12", "2025-07-03", 16000, PHU_CUONG, BEN_NGHE),
             quoted("c12", "SAME_PROVINCE", 16000, 142000, 0, 142000, None, "2025-07-03", "2025-07-04")),
        ]),
        block("c-truck-hub-across-the-merger", [
            # 15000 g: 38000 + 28 x 6000 = 206000; diesel 3 % = 6180; 212180 -> 212000. Nam 20 kg.
            (order("c13", "2025-06-30", 15000, PHU_CUONG, HANG_BAC),
             quoted("c13", "CROSS_REGION", 15000, 206000, 6180, 212000, None, "2025-06-30", "2025-07-03")),
            # 10000 g: 38000 + 18 x 6000 = 146000; 4380; 150380 -> 150000. Nam has 5 kg -> 07-01.
            (order("c14", "2025-06-30", 10000, BEN_NGHE, HANG_DAO),
             quoted("c14", "CROSS_REGION", 10000, 146000, 4380, 150000, None, "2025-07-01", "2025-07-04")),
            # 07-01: Sài Gòn -> Hoàn Kiếm, CROSS_REGION as c13. Nam has 10 kg left -> 07-02.
            (order("c15", "2025-07-01", 15000, BEN_NGHE, HANG_BAC),
             quoted("c15", "CROSS_REGION", 15000, 206000, 6180, 212000, None, "2025-07-02", "2025-07-05")),
        ]),
    ]


# DS-D: the example data with another road graph and mapping. Roads from
# 2025-09-01, motorbike up to 50 km, one extra day per full 100 km.
# HN-HD 110, HN-HY 60, HY-HD 40, HN-BN 30, BN-HD 50, HD-HP 60; CT-HG 40, VL-CT 35;
# Cà Mau has no road. So HN-HD = 80 (through BN), HN-HP = 140, HY-HP = 100.
# Mapping 07-01: Hải Dương/Trần Phú -> Hải Phòng/Lê Thanh Nghị,
# Hậu Giang/Phường 5 -> Cần Thơ/Vị Thanh, Cà Mau/Phường 5 -> Cà Mau/An Xuyên, ...
# Fuel 08-28: petrol 21150 (1 step, 3 %), diesel 20480 (2 steps, 6 %).
def ds_d():
    tran_phu = old("Trần Phú", "Hải Dương", "Hải Dương")
    hong_bang = old("Hoàng Văn Thụ", "Hồng Bàng", "Hải Phòng")
    dong_ngan = old("Đông Ngàn", "Từ Sơn", "Bắc Ninh")
    nhu_quynh = old("Như Quỳnh", "Văn Lâm", "Hưng Yên")
    tan_an = old("Tân An", "Ninh Kiều", "Cần Thơ")
    vi_thanh = old("Phường 5", "Vị Thanh", "Hậu Giang")
    vinh_long = old("Phường 1", "Vĩnh Long", "Vĩnh Long")
    ca_mau = old("Phường 5", "Cà Mau", "Cà Mau")
    return [
        block("d-routes", [
            # HN -> HP/Lê Thanh Nghị: SAME_REGION 30000. Depots HN-HD 80 (BN), truck;
            # 6 % = 1800; 31800 -> 32000. Transit 2 + 0.
            (order("d01", "2025-09-08", 1000, HANG_BAC, tran_phu),
             quoted("d01", "SAME_REGION", 1000, 30000, 1800, 32000, 80, "2025-09-08", "2025-09-10")),
            # HN -> HP/Hồng Bàng: 140 km, transit 2 + 1.
            (order("d02", "2025-09-08", 1000, HANG_BAC, hong_bang),
             quoted("d02", "SAME_REGION", 1000, 30000, 1800, 32000, 140, "2025-09-08", "2025-09-11")),
            # New format of d01's destination: its depot is Hải Dương. Same as d01.
            (order("d03", "2025-09-08", 1000, HANG_BAC, new("Lê Thanh Nghị", "Hải Phòng")),
             quoted("d03", "SAME_REGION", 1000, 30000, 1800, 32000, 80, "2025-09-08", "2025-09-10")),
            # BN -> HD 50 km = limit: motorbike, petrol 3 % = 900; 30900 -> 31000.
            (order("d04", "2025-09-08", 1000, dong_ngan, tran_phu),
             quoted("d04", "SAME_REGION", 1000, 30000, 900, 31000, 50, "2025-09-08", "2025-09-10")),
            # HY -> HP: 40 + 60 = 100, exactly one extra day. Truck, 32000.
            (order("d05", "2025-09-08", 1000, nhu_quynh, hong_bang),
             quoted("d05", "SAME_REGION", 1000, 30000, 1800, 32000, 100, "2025-09-08", "2025-09-11")),
            # HD -> HP within the new province Hải Phòng: SAME_PROVINCE 22000, but
            # 60 km > 50: truck, diesel 6 % = 1320; 23320 -> 23000. Transit 1 + 0.
            (order("d06", "2025-09-08", 1000, tran_phu, hong_bang),
             quoted("d06", "SAME_PROVINCE", 1000, 22000, 1320, 23000, 60, "2025-09-08", "2025-09-09")),
        ]),
        block("d-disconnected-and-roadless", [
            # Another component.
            (order("d07", "2025-09-08", 1000, tan_an, HANG_BAC), rejected("d07", "NO_ROUTE")),
            # CT/Ninh Kiều -> CT/Vị Thanh: SAME_PROVINCE 22000; 40 km motorbike; 3 % = 660 -> 23000.
            (order("d08", "2025-09-08", 1000, tan_an, vi_thanh),
             quoted("d08", "SAME_PROVINCE", 1000, 22000, 660, 23000, 40, "2025-09-08", "2025-09-09")),
            # HG -> VL: 40 + 35 = 75, truck. CT vs VL: SAME_REGION 30000; 6 % -> 32000.
            (order("d09", "2025-09-08", 1000, vi_thanh, vinh_long),
             quoted("d09", "SAME_REGION", 1000, 30000, 1800, 32000, 75, "2025-09-08", "2025-09-10")),
            # Cà Mau has no road; the same depot is 0 km: motorbike, LOCAL 15000, 450 -> 15000.
            (order("d10", "2025-09-08", 1000, ca_mau, new("An Xuyên", "Cà Mau")),
             quoted("d10", "LOCAL", 1000, 15000, 450, 15000, 0, "2025-09-08", "2025-09-08")),
            (order("d11", "2025-09-08", 1000, ca_mau, tan_an), rejected("d11", "NO_ROUTE")),
            # Before the roads date there is no NO_ROUTE. CROSS_REGION 38000, diesel 6 % = 2280;
            # 40280 -> 40000. Transit 3.
            (order("d12", "2025-08-31", 1000, tan_an, HANG_BAC),
             quoted("d12", "CROSS_REGION", 1000, 38000, 2280, 40000, None, "2025-08-31", "2025-09-03")),
        ]),
    ]


# DS-E: the example data; names with prefixes, case, spacing and NFD.
# 06-30: petrol 21507, 1 step, 3 %. 07-07: petrol 19906, none.
def ds_e():
    nfd_hcm = "Hồ Chí Minh"
    local_0630 = lambda oid: quoted(oid, "LOCAL", 800, 15000, 450, 15000, None, "2025-06-30", "2025-06-30")
    return [
        block("e-prefix-case-spacing-nfd", [
            (order("e01", "2025-06-30", 800, BEN_NGHE, old("bến thành", "q 1", "thành phố hồ chí minh")), local_0630("e01")),
            (order("e02", "2025-06-30", 800, BEN_NGHE, old("Bến Thành", "Q. 1", "  TP.  Hồ  Chí   Minh ")), local_0630("e02")),
            (order("e03", "2025-06-30", 800, BEN_NGHE, old("Bến Thành", "Quận 1", nfd_hcm)), local_0630("e03")),
            # "Q1": no dot or space after Q, so it is not "1": SAME_PROVINCE 22000, 660 -> 23000.
            (order("e04", "2025-06-30", 800, BEN_NGHE, old("Bến Thành", "Q1", "Hồ Chí Minh")),
             quoted("e04", "SAME_PROVINCE", 800, 22000, 660, 23000, None, "2025-06-30", "2025-07-01")),
            (order("e05", "2025-06-30", 800, BEN_NGHE, old("Bến Thành", "Quận 1", "HCM")), rejected("e05", "UNKNOWN_PROVINCE")),
            # Only one prefix is dropped.
            (order("e06", "2025-06-30", 800, BEN_NGHE, old("Bến Thành", "Quận 1", "Tỉnh TP Hồ Chí Minh")),
             rejected("e06", "UNKNOWN_PROVINCE")),
        ]),
        block("e-more-prefixes", [
            # LOCAL 1500 g: 15000 + 3000 = 18000; 540; 18540 -> 19000.
            (order("e07", "2025-06-30", 1500, old("Phú Cường", "TP. Thủ Dầu Một", "Tỉnh Bình Dương"),
                   old("Chánh Nghĩa", "Thủ Dầu Một", "bình dương")),
             quoted("e07", "LOCAL", 1500, 18000, 540, 19000, None, "2025-06-30", "2025-06-30")),
            # "hà nội" keeps its H (no dot or space after it); "H. Hoàn Kiếm" drops it. LOCAL 15000.
            (order("e08", "2025-06-30", 1000, old("Hàng Bạc", "Hoàn Kiếm", "hà nội"), old("Hàng Đào", "H. Hoàn Kiếm", "Hà Nội")),
             quoted("e08", "LOCAL", 1000, 15000, 450, 15000, None, "2025-06-30", "2025-06-30")),
            (order("e09", "2025-06-30", 1000, old("Hàng Bạc", "Thị xã Hoàn Kiếm", "Hà Nội"), old("Hàng Đào", "TX Hoàn Kiếm", "Hà Nội")),
             quoted("e09", "LOCAL", 1000, 15000, 450, 15000, None, "2025-06-30", "2025-06-30")),
        ]),
        block("e-after-the-merger", [
            # Phú Cường -> HCM/Thủ Dầu Một; Sài Gòn: SAME_PROVINCE 22000 + 4000 = 26000; no surcharge.
            (order("e10", "2025-07-07", 1500, old("P. Phú Cường", "Thủ Dầu Một", "tỉnh bình dương"),
                   new("phường sài gòn", "TP Hồ Chí Minh")),
             quoted("e10", "SAME_PROVINCE", 1500, 26000, 0, 26000, None, "2025-07-07", "2025-07-08")),
            # Both Hà Nội/Hoàn Kiếm: LOCAL 15000.
            (order("e11", "2025-07-07", 1000, new("X. Hoàn Kiếm", "Hà Nội"), new("Thị trấn Hoàn Kiếm", "hà  nội")),
             quoted("e11", "LOCAL", 1000, 15000, 0, 15000, None, "2025-07-07", "2025-07-07")),
            # Bến Nghé -> Sài Gòn; "SÀI GÒN" in capitals: LOCAL 15000.
            (order("e12", "2025-07-07", 800, old("bến nghé", "Q.1", "hồ chí minh"), new("SÀI GÒN", "HỒ CHÍ MINH")),
             quoted("e12", "LOCAL", 800, 15000, 0, 15000, None, "2025-07-07", "2025-07-07")),
        ]),
    ]


def ds_a_boundaries():
    """The day after each DS-A date, and orders that slip across a fuel board and
    the roads date (both keep the rules of their order date)."""
    return [
        block("a-day-after-each-date", [
            # As a02: board 05-10, 48000.
            (order("ab01", "2025-05-11", 2500, PHU_CUONG, BEN_NGHE),
             quoted("ab01", "SAME_REGION", 2500, 47000, 940, 48000, None, "2025-05-11", "2025-05-14")),
            # As a04: board 08-01, diesel below the reference.
            (order("ab02", "2025-08-02", 2500, PHU_CUONG, BEN_NGHE),
             quoted("ab02", "SAME_REGION", 2500, 47000, 0, 47000, None, "2025-08-02", "2025-08-05")),
            # As a06: roads on, motorbike from the BD hub, 10 km.
            (order("ab03", "2025-08-11", 1000, PHU_CUONG, QUANG_VINH),
             quoted("ab03", "SAME_REGION", 1000, 40000, 1600, 42000, 10, "2025-08-11", "2025-08-14")),
            # As a08: merged, SAME_PROVINCE 23000, petrol 4 % = 920 -> 24000.
            (order("ab04", "2025-08-16", 3000, PHU_CUONG, BEN_NGHE),
             quoted("ab04", "SAME_PROVINCE", 3000, 23000, 920, 24000, 30, "2025-08-16", "2025-08-17")),
            # Day before the third board: still 08-01's petrol, 920.
            (order("ab05", "2025-09-30", 3000, PHU_CUONG, BEN_NGHE),
             quoted("ab05", "SAME_PROVINCE", 3000, 23000, 920, 24000, 30, "2025-09-30", "2025-10-01")),
            # As a12: capped at 10 % = 2300 -> 25000.
            (order("ab06", "2025-10-02", 3000, PHU_CUONG, BEN_NGHE),
             quoted("ab06", "SAME_PROVINCE", 3000, 23000, 2300, 25000, 30, "2025-10-02", "2025-10-03")),
        ]),
        # Truck hub Nam 100 kg. ab07 as a05 (40000, no surcharge). ab08 99000 g:
        # 40000 + ceil(97000/1000)=97 x 7000 = 719000; diesel 19999 none; fills Nam on 08-09.
        # ab09 slips to the roads date 08-10 and keeps the truck, no distance, no extra days.
        block("a-slip-across-the-roads-date", [
            (order("ab07", "2025-08-09", 1000, PHU_CUONG, QUANG_VINH),
             quoted("ab07", "SAME_REGION", 1000, 40000, 0, 40000, None, "2025-08-09", "2025-08-12")),
            (order("ab08", "2025-08-09", 99000, PHU_CUONG, QUANG_VINH),
             quoted("ab08", "SAME_REGION", 99000, 719000, 0, 719000, None, "2025-08-09", "2025-08-12")),
            (order("ab09", "2025-08-09", 1000, PHU_CUONG, QUANG_VINH),
             quoted("ab09", "SAME_REGION", 1000, 40000, 0, 40000, None, "2025-08-10", "2025-08-13")),
        ]),
        # ab10 as a03 (diesel 21000, 940). ab11 97500 g: 40000 + ceil(95500/1000)=96 x 7000
        # = 712000; 2 % = 14240; 726240 -> 726000; fills Nam on 07-31. ab12 slips to 08-01
        # and keeps the 05-10 diesel price.
        block("a-slip-across-a-fuel-board", [
            (order("ab10", "2025-07-31", 2500, PHU_CUONG, BEN_NGHE),
             quoted("ab10", "SAME_REGION", 2500, 47000, 940, 48000, None, "2025-07-31", "2025-08-03")),
            (order("ab11", "2025-07-31", 97500, PHU_CUONG, BEN_NGHE),
             quoted("ab11", "SAME_REGION", 97500, 712000, 14240, 726000, None, "2025-07-31", "2025-08-03")),
            (order("ab12", "2025-07-31", 2500, PHU_CUONG, BEN_NGHE),
             quoted("ab12", "SAME_REGION", 2500, 47000, 940, 48000, None, "2025-08-01", "2025-08-04")),
        ]),
    ]


# Boundaries of the example data: fuel 06-26, 07-03, 08-28; capacity 06-01 and
# 07-01 (= merger); roads 09-01. Example fees: LOCAL 15000/3000 t0,
# SAME_PROVINCE 22000/4000 t1, SAME_REGION 30000/5000 t2, CROSS_REGION 38000/6000 t3,
# first 1000 g, extra 500 g; petrol ref 20000, diesel ref 18000, 3 %, cap 15 %.
# Fuel: 06-26 petrol 21507, diesel 19707 (1 step each); 07-03 19906, 18408 (none);
# 08-28 21150 (1 step), 20480 (2 steps).
def example_boundaries():
    di_an = old("Dĩ An", "Dĩ An", "Bình Dương")
    thach_thang = old("Thạch Thang", "Hải Châu", "Đà Nẵng")
    hoa_khanh = old("Hòa Khánh", "Liên Chiểu", "Đà Nẵng")
    return [
        # The first capacity board (06-01) is before the first fuel board.
        block("x-first-capacity-board", [
            (order("x01", "2025-05-31", 1000, BEN_NGHE, BEN_THANH), rejected("x01", "NO_PRICE_BOARD")),
            (order("x02", "2025-06-01", 1000, BEN_NGHE, BEN_THANH), rejected("x02", "NO_PRICE_BOARD")),
            (order("x03", "2025-06-02", 1000, BEN_NGHE, BEN_THANH), rejected("x03", "NO_PRICE_BOARD")),
        ]),
        # LOCAL 2000 g: 15000 + 2 x 3000 = 21000; 3 % = 630; 21630 -> 22000.
        block("x-first-fuel-board", [
            (order("x04", "2025-06-25", 2000, BEN_NGHE, BEN_THANH), rejected("x04", "NO_PRICE_BOARD")),
            (order("x05", "2025-06-26", 2000, BEN_NGHE, BEN_THANH),
             quoted("x05", "LOCAL", 2000, 21000, 630, 22000, None, "2025-06-26", "2025-06-26")),
            (order("x06", "2025-06-27", 2000, BEN_NGHE, BEN_THANH),
             quoted("x06", "LOCAL", 2000, 21000, 630, 22000, None, "2025-06-27", "2025-06-27")),
        ]),
        # After the merger Sài Gòn -> Bến Thành is SAME_PROVINCE; HCM hub 80 kg.
        # 2000 g: 22000 + 2 x 4000 = 30000; on 07-02 (board 06-26) 3 % = 900 -> 31000;
        # from 07-03 no surcharge. x08 78000 g: 22000 + 154 x 4000 = 638000; 3 % = 19140;
        # 657140 -> 657000; fills 07-02. x09 slips to 07-03 and keeps 06-26's price.
        block("x-second-fuel-board", [
            (order("x07", "2025-07-02", 2000, BEN_NGHE, BEN_THANH),
             quoted("x07", "SAME_PROVINCE", 2000, 30000, 900, 31000, None, "2025-07-02", "2025-07-03")),
            (order("x08", "2025-07-02", 78000, BEN_NGHE, BEN_THANH),
             quoted("x08", "SAME_PROVINCE", 78000, 638000, 19140, 657000, None, "2025-07-02", "2025-07-03")),
            (order("x09", "2025-07-02", 2000, BEN_NGHE, BEN_THANH),
             quoted("x09", "SAME_PROVINCE", 2000, 30000, 900, 31000, None, "2025-07-03", "2025-07-04")),
            (order("x10", "2025-07-03", 2000, BEN_NGHE, BEN_THANH),
             quoted("x10", "SAME_PROVINCE", 2000, 30000, 0, 30000, None, "2025-07-03", "2025-07-04")),
            (order("x11", "2025-07-04", 2000, BEN_NGHE, BEN_THANH),
             quoted("x11", "SAME_PROVINCE", 2000, 30000, 0, 30000, None, "2025-07-04", "2025-07-05")),
        ]),
        # HN -> HCM, CROSS_REGION truck, hub Bắc 100 kg. 1000 g: 38000; on 08-27
        # (board 07-03, diesel 408 above) none; from 08-28 6 % = 2280; 40280 -> 40000.
        # x13 99000 g: 38000 + 196 x 6000 = 1214000, none; fills 08-27. x14 slips to 08-28
        # and keeps no surcharge.
        block("x-third-fuel-board", [
            (order("x12", "2025-08-27", 1000, HANG_BAC, BEN_NGHE),
             quoted("x12", "CROSS_REGION", 1000, 38000, 0, 38000, None, "2025-08-27", "2025-08-30")),
            (order("x13", "2025-08-27", 99000, HANG_BAC, BEN_NGHE),
             quoted("x13", "CROSS_REGION", 99000, 1214000, 0, 1214000, None, "2025-08-27", "2025-08-30")),
            (order("x14", "2025-08-27", 1000, HANG_BAC, BEN_NGHE),
             quoted("x14", "CROSS_REGION", 1000, 38000, 0, 38000, None, "2025-08-28", "2025-08-31")),
            (order("x15", "2025-08-28", 1000, HANG_BAC, BEN_NGHE),
             quoted("x15", "CROSS_REGION", 1000, 38000, 2280, 40000, None, "2025-08-28", "2025-08-31")),
            (order("x16", "2025-08-29", 1000, HANG_BAC, BEN_NGHE),
             quoted("x16", "CROSS_REGION", 1000, 38000, 2280, 40000, None, "2025-08-29", "2025-09-01")),
        ]),
        # Merger and the 07-01 capacity board. BD hub 20 kg until 06-30; from 07-01 the
        # BD address uses HCM (80 kg). Fuel board 06-26 throughout: 3 %.
        block("x-merger-and-second-capacity-board", [
            # 20000 g: 22000 + 38 x 4000 = 174000; 5220; 179220 -> 179000. Fills BD.
            (order("x17", "2025-06-30", 20000, PHU_CUONG, di_an),
             quoted("x17", "SAME_PROVINCE", 20000, 174000, 5220, 179000, None, "2025-06-30", "2025-07-01")),
            # Slips into the HCM hub on 07-01. 22000; 660; 23000.
            (order("x18", "2025-06-30", 1000, PHU_CUONG, di_an),
             quoted("x18", "SAME_PROVINCE", 1000, 22000, 660, 23000, None, "2025-07-01", "2025-07-02")),
            (order("x19", "2025-06-30", 21000, PHU_CUONG, di_an), rejected("x19", "TOO_HEAVY")),
            # Merger day: HCM/Thủ Dầu Một -> HCM/Sài Gòn, SAME_PROVINCE; 21000 g fits 80 kg.
            # 22000 + 40 x 4000 = 182000; 5460; 187460 -> 187000.
            (order("x20", "2025-07-01", 21000, PHU_CUONG, BEN_NGHE),
             quoted("x20", "SAME_PROVINCE", 21000, 182000, 5460, 187000, None, "2025-07-01", "2025-07-02")),
            (order("x21", "2025-07-02", 1000, PHU_CUONG, BEN_NGHE),
             quoted("x21", "SAME_PROVINCE", 1000, 22000, 660, 23000, None, "2025-07-02", "2025-07-03")),
        ]),
        # Đà Nẵng hub: 40 kg until 06-30, 60 kg from 07-01 (board of the pickup day).
        # 40000 g: 22000 + 78 x 4000 = 334000; 10020; 344020 -> 344000.
        # 30000 g: 22000 + 58 x 4000 = 254000; 7620; 261620 -> 262000.
        # Two 30 kg orders share 07-01 only with the 60 kg board.
        block("x-capacity-board-grows-at-the-merger", [
            (order("x22", "2025-06-30", 40000, thach_thang, hoa_khanh),
             quoted("x22", "SAME_PROVINCE", 40000, 334000, 10020, 344000, None, "2025-06-30", "2025-07-01")),
            (order("x23", "2025-06-30", 30000, thach_thang, hoa_khanh),
             quoted("x23", "SAME_PROVINCE", 30000, 254000, 7620, 262000, None, "2025-07-01", "2025-07-02")),
            (order("x24", "2025-06-30", 30000, thach_thang, hoa_khanh),
             quoted("x24", "SAME_PROVINCE", 30000, 254000, 7620, 262000, None, "2025-07-01", "2025-07-02")),
            (order("x25", "2025-06-30", 1000, thach_thang, hoa_khanh),
             quoted("x25", "SAME_PROVINCE", 1000, 22000, 660, 23000, None, "2025-07-02", "2025-07-03")),
        ]),
        # Roads from 09-01. Trấn Biên, ĐN -> Sài Gòn, HCM: SAME_REGION 1500 g = 35000.
        # 08-31: truck, diesel 6 % = 2100; 37100 -> 37000; Nam hub 100 kg; transit 2.
        # x27 98500 g: 30000 + 195 x 5000 = 1005000; 6 % = 60300; 1065300 -> 1065000;
        # fills Nam. x28 slips to 09-01 and stays a truck with no distance.
        # From 09-01: 35 km motorbike, ĐN hub, petrol 3 % = 1050; 36050 -> 36000.
        block("x-roads-date", [
            (order("x26", "2025-08-31", 1500, QUANG_VINH, BEN_NGHE),
             quoted("x26", "SAME_REGION", 1500, 35000, 2100, 37000, None, "2025-08-31", "2025-09-02")),
            (order("x27", "2025-08-31", 98500, QUANG_VINH, BEN_NGHE),
             quoted("x27", "SAME_REGION", 98500, 1005000, 60300, 1065000, None, "2025-08-31", "2025-09-02")),
            (order("x28", "2025-08-31", 1500, QUANG_VINH, BEN_NGHE),
             quoted("x28", "SAME_REGION", 1500, 35000, 2100, 37000, None, "2025-09-01", "2025-09-03")),
            (order("x29", "2025-09-01", 1500, QUANG_VINH, BEN_NGHE),
             quoted("x29", "SAME_REGION", 1500, 35000, 1050, 36000, 35, "2025-09-01", "2025-09-03")),
            (order("x30", "2025-09-02", 1500, QUANG_VINH, BEN_NGHE),
             quoted("x30", "SAME_REGION", 1500, 35000, 1050, 36000, 35, "2025-09-02", "2025-09-04")),
        ]),
    ]


def write(name, blocks):
    path = os.path.join(HERE, name, "scenarios.json")
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as f:
        json.dump(blocks, f, ensure_ascii=False, indent=1)
        f.write("\n")
    print(path, sum(len(b["orders"]) for b in blocks), "orders")


if __name__ == "__main__":
    write("ds-a", ds_a() + ds_a_boundaries())
    write("ds-b", ds_b())
    write("ds-c", ds_c())
    write("ds-d", ds_d())
    write("ds-e", ds_e())
    write("boundaries", example_boundaries())
