D = "judge-j1"
def A(ward=None, district=None, province=None):
    a = {}
    if ward is not None: a["ward"] = ward
    if district is not None: a["district"] = district
    if province is not None: a["province"] = province
    return a
BN = A("Bến Nghé","Quận 1","Hồ Chí Minh"); BT = A("Bến Thành","Quận 1","Hồ Chí Minh")
TP = A("Tân Phong","Quận 7","Hồ Chí Minh"); TQ = A("Tân Quy","Quận 7","Hồ Chí Minh")
BD = A("Phú Cường","Thủ Dầu Một","Bình Dương"); DN = A("Quang Vinh","Biên Hòa","Đồng Nai")
BP = A("Tân Phú","Đồng Xoài","Bình Phước"); HB = A("Hàng Bạc","Hoàn Kiếm","Hà Nội"); HD = A("Hàng Đào","Hoàn Kiếm","Hà Nội")
SG = A("Sài Gòn",None,"Hồ Chí Minh"); TDM = A("Thủ Dầu Một",None,"Hồ Chí Minh")
HA = A("Hội An",None,"Đà Nẵng"); HC = A("Hải Châu",None,"Đà Nẵng"); HK = A("Hoàn Kiếm",None,"Hà Nội")
TB = A("Trấn Biên",None,"Đồng Nai"); BPn = A("Bình Phước",None,"Đồng Nai")
def O(i, d, f, t, w=1000, **kw):
    o = {"order_id": i, "created_at": d, "from": f, "to": t}
    if w is not Ellipsis: o["weight_g"] = w
    o.update(kw); return o
BLOCKS = [
 ("B1", D, [(O("b1","2025-06-09",A("x","y","Atlantis"),BN), "NO_PRICE_BOARD")]),
 ("B2", D, [
   (O("b2-1","2025-06-15",BN,BT,2001), ("LOCAL",2001,11000,220,11000,None,"2025-06-15","2025-06-15")),
   (O("b2-2","2025-06-15",BN,BT,5750), ("LOCAL",5750,25000,500,26000,None,"2025-06-15","2025-06-15")),
   (O("b2-3","2025-06-15",BN,BT,2250), ("LOCAL",2250,11000,220,11000,None,"2025-06-16","2025-06-16")),
   (O("b2-4","2025-06-15",BN,BT,2249), ("LOCAL",2249,11000,220,11000,None,"2025-06-15","2025-06-15")),
 ]),
 ("B3", D, [
   (O("b3-1","2025-06-15",BD,BN,1000,length_cm=31,width_cm=17,height_cm=13), ("SAME_REGION",1371,30000,1800,32000,None,"2025-06-15","2025-06-17")),
   ('{"order_id":"b3-2","created_at":"2025-06-15","weight_g":1000.0,"length_cm":31.0,"width_cm":17,"height_cm":13.00,"from":{"ward":"Phú Cường","district":"Thủ Dầu Một","province":"Bình Dương"},"to":{"ward":"Bến Nghé","district":"Quận 1","province":"Hồ Chí Minh"}}', ("SAME_REGION",1371,30000,1800,32000,None,"2025-06-15","2025-06-17")),
   (O("b3-3","2025-06-15",BD,BN,1000,length_cm=30,width_cm=20,height_cm=21), ("SAME_REGION",2520,39000,2340,41000,None,"2025-06-15","2025-06-17")),
 ]),
 ("B4", D, [
   (O("b4-01","2025-06-20",BN,BT,1500.0), ("LOCAL",1500,10000,200,10000,None,"2025-06-20","2025-06-20")),
   (O("b4-02","2025-06-20",BN,BT,1.5), "BAD_WEIGHT"),
   (O("b4-03","2025-06-20",BN,BT,"1500"), "BAD_WEIGHT"),
   (O("b4-04","2025-06-20",BN,BT,None), "BAD_WEIGHT"),
   (O("b4-05","2025-06-20",BN,BT,True), "BAD_WEIGHT"),
   (O("b4-06","2025-06-20",BN,BT,...), "BAD_WEIGHT"),
   (O("b4-07","2025-06-20",BN,BT,0), "BAD_WEIGHT"),
   (O("b4-08","2025-06-20",BN,BT,-5), "BAD_WEIGHT"),
   ('{"order_id":"b4-09","created_at":"2025-06-20","weight_g":1e3,"from":{"ward":"Bến Nghé","district":"Quận 1","province":"Hồ Chí Minh"},"to":{"ward":"Bến Thành","district":"Quận 1","province":"Hồ Chí Minh"}}', ("LOCAL",1000,10000,200,10000,None,"2025-06-20","2025-06-20")),
   (O("b4-10","2025-06-20",BN,BT,1000,length_cm=10), "BAD_DIMENSIONS"),
   (O("b4-11","2025-06-20",BN,BT,1000,length_cm=10,width_cm=10), "BAD_DIMENSIONS"),
   (O("b4-12","2025-06-20",BN,BT,1000,length_cm=None,width_cm=None,height_cm=None), ("LOCAL",1000,10000,200,10000,None,"2025-06-20","2025-06-20")),
   (O("b4-13","2025-06-20",BN,BT,1000,length_cm=10,width_cm=None,height_cm=None), "BAD_DIMENSIONS"),
   (O("b4-14","2025-06-20",BN,BT,1000,length_cm="10",width_cm=10,height_cm=10), "BAD_DIMENSIONS"),
   (O("b4-15","2025-06-20",BN,BT,1000,length_cm=0,width_cm=10,height_cm=10), "BAD_DIMENSIONS"),
   (O("b4-16","2025-06-20",BN,BT,1000,length_cm=10.5,width_cm=10,height_cm=10), "BAD_DIMENSIONS"),
   (O("b4-17","2025-06-20",BN,BT,1.5,length_cm=10), "BAD_WEIGHT"),
   (O("b4-18","2025-06-20",A("x","y","Atlantis"),BT,1.5), "UNKNOWN_PROVINCE"),
   (O("b4-19","2025-06-20",A("Bến Nghé",None,"Hồ Chí Minh"),A("x","y","Atlantis")), "UNKNOWN_PROVINCE"),
   (O("b4-20","2025-06-20",A("Bến Nghé",None,"Hồ Chí Minh"),BT,1.5), "MISSING_DISTRICT"),
   (O("b4-21","2025-06-20",BN,A("Bến Thành","","Hồ Chí Minh")), "MISSING_DISTRICT"),
   (O("b4-22","2025-06-20",BN,A("Bến Thành","   ","Hồ Chí Minh")), "MISSING_DISTRICT"),
   ('{"order_id":"b4-23","created_at":"2025-06-20","weight_g":1e30,"from":{"ward":"Bến Nghé","district":"Quận 1","province":"Hồ Chí Minh"},"to":{"ward":"Bến Thành","district":"Quận 1","province":"Hồ Chí Minh"}}', "TOO_HEAVY"),
   ('{"order_id":"b4-24","created_at":"2025-06-20","weight_g":99999999999999999999,"from":{"ward":"Bến Nghé","district":"Quận 1","province":"Hồ Chí Minh"},"to":{"ward":"Bến Thành","district":"Quận 1","province":"Hồ Chí Minh"}}', "TOO_HEAVY"),
   (O("b4-25","2025-06-20",BN,BT,1,length_cm=100000,width_cm=100000,height_cm=100000), "TOO_HEAVY"),
   (O("b4-26","2025-06-20",BN,BT,1,length_cm=10,width_cm=10,height_cm=10), ("LOCAL",200,10000,200,10000,None,"2025-06-20","2025-06-20")),
   ('{"order_id":"b4-27","created_at":"2025-06-20","weight_g":10.0e2,"from":{"ward":"Bến Nghé","district":"Quận 1","province":"Hồ Chí Minh"},"to":{"ward":"Bến Thành","district":"Quận 1","province":"Hồ Chí Minh"}}', ("LOCAL",1000,10000,200,10000,None,"2025-06-20","2025-06-20")),
   (O("b4-28","2025-06-20",BN,BT,1500.5), "BAD_WEIGHT"),
   (O("b4-29","2025-06-20",BN,BT,"x",length_cm=10,width_cm=10,height_cm=10), "BAD_WEIGHT"),
   (O("b4-30","2025-06-20",BN,BT,10001), "TOO_HEAVY"),
   (O("b4-31","2025-06-20",BN,BT,10000), ("LOCAL",10000,42000,840,43000,None,"2025-06-21","2025-06-21")),
   (O("b4-32","2025-06-20",BN,BT,1000,length_cm=False,width_cm=10,height_cm=10), "BAD_DIMENSIONS"),
   (O("b4-33","2025-06-20",BN,BT,[1000]), "BAD_WEIGHT"),
   (O("b4-34","2025-06-20",BN,BT,{"g":1}), "BAD_WEIGHT"),
 ]),
 ("B5", D, [
   (O("b5-01","2025-07-25",BN,DN), ("SAME_REGION",1000,30000,2100,32000,45,"2025-07-25","2025-07-27")),
   (O("b5-02","2025-07-25",BD,BN), ("SAME_REGION",1000,30000,0,30000,30,"2025-07-25","2025-07-27")),
   (O("b5-03","2025-07-25",BP,DN), ("SAME_REGION",1000,30000,2100,32000,100,"2025-07-25","2025-07-28")),
   (O("b5-04","2025-07-25",BN,HB), "NO_ROUTE"),
   (O("b5-05","2025-07-25",HB,HD), ("LOCAL",1000,10000,0,10000,0,"2025-07-25","2025-07-25")),
   (O("b5-06","2025-07-25",BP,BN), ("SAME_REGION",1000,30000,2100,32000,115,"2025-07-25","2025-07-28")),
   (O("b5-07","2025-07-19",BD,BN), ("SAME_REGION",1000,30000,2100,32000,None,"2025-07-19","2025-07-21")),
   (O("b5-08","2025-07-20",BD,BN), ("SAME_REGION",1000,30000,0,30000,30,"2025-07-20","2025-07-22")),
   (O("b5-09","2025-07-25",A("Không Có","Hoàn Kiếm","Hà Nội"),HB), ("LOCAL",1000,10000,0,10000,0,"2025-07-25","2025-07-25")),
   (O("b5-10","2025-07-25",BN,TP), ("SAME_PROVINCE",1000,20000,0,20000,0,"2025-07-25","2025-07-26")),
 ]),
 ("B6", D, [
   (O("b6-01","2025-07-31",BD,BD,5000), ("LOCAL",5000,22000,0,22000,0,"2025-07-31","2025-07-31")),
   (O("b6-02","2025-07-31",BD,BD,4000), ("LOCAL",4000,18000,0,18000,0,"2025-08-01","2025-08-01")),
   (O("b6-03","2025-07-31",BD,BD,6000), "TOO_HEAVY"),
   (O("b6-04","2025-08-01",TDM,TDM,16000), ("LOCAL",16000,66000,0,66000,0,"2025-08-01","2025-08-01")),
   (O("b6-05","2025-08-01",BN,SG), ("LOCAL",1000,10000,0,10000,0,"2025-08-02","2025-08-02")),
   (O("b6-06","2025-07-31",BN,BT), ("LOCAL",1000,10000,0,10000,0,"2025-07-31","2025-07-31")),
   (O("b6-07","2025-07-31",BD,BD), ("LOCAL",1000,10000,0,10000,0,"2025-08-02","2025-08-02")),
   (O("b6-08","2025-08-02",SG,SG,19000), ("LOCAL",19000,78000,0,78000,0,"2025-08-03","2025-08-03")),
   (O("b6-09","2025-08-02",SG,SG,21000), "TOO_HEAVY"),
   (O("b6-10","2025-08-03",SG,SG,6000), ("LOCAL",6000,26000,0,26000,0,"2025-08-03","2025-08-03")),
   (O("b6-11","2025-07-31",TP,TQ), ("LOCAL",1000,10000,0,10000,0,"2025-07-31","2025-07-31")),
   (O("b6-12","2025-08-01",TP,TQ), ("LOCAL",1000,10000,0,10000,0,"2025-08-02","2025-08-02")),
   (O("b6-13","2025-08-01",BN,BT), ("SAME_PROVINCE",1000,20000,0,20000,0,"2025-08-02","2025-08-03")),
   (O("b6-14","2025-07-31",BN,BT), ("LOCAL",1000,10000,0,10000,0,"2025-07-31","2025-07-31")),
 ]),
 ("B7", D, [
   (O("D1","2025-06-20",BN,BT,1000), ("LOCAL",1000,10000,200,10000,None,"2025-06-20","2025-06-20")),
   (O("D1","2025-06-20",BD,HB,9000), {"e":("LOCAL",1000,10000,200,10000,None,"2025-06-20","2025-06-20"),"dup":True}),
   (O("d1","2025-06-20",BN,BT,9000), ("LOCAL",9000,38000,760,39000,None,"2025-06-20","2025-06-20")),
   (O("D2","2025-06-20",BN,BT,"x"), "BAD_WEIGHT"),
   (O("D2","2025-06-20",BN,BT,1000), {"e":"BAD_WEIGHT","dup":True}),
   (O("D1 ","2025-06-20",BN,BT,1), ("LOCAL",1,10000,200,10000,None,"2025-06-21","2025-06-21")),
   (O("D1","2025-01-01",BN,BT,1), {"e":("LOCAL",1000,10000,200,10000,None,"2025-06-20","2025-06-20"),"dup":True}),
 ]),
 ("B8", D, [
   (O("b8-01","2025-08-25",HA,HC), ("SAME_PROVINCE",1000,20000,0,20000,70,"2025-08-25","2025-08-26")),
   (O("b8-02","2025-08-25",HK,HC), "NO_ROUTE"),
   (O("b8-03","2025-08-20",SG,SG), ("LOCAL",1000,10000,600,11000,0,"2025-08-20","2025-08-20")),
   (O("b8-04","2025-08-19",SG,SG), ("LOCAL",1000,10000,0,10000,0,"2025-08-19","2025-08-19")),
   (O("b8-05","2025-08-25",SG,TB), ("SAME_REGION",1000,30000,0,30000,45,"2025-08-25","2025-08-27")),
   (O("b8-06","2025-08-25",BPn,TB), ("SAME_PROVINCE",1000,20000,0,20000,100,"2025-08-25","2025-08-27")),
   (O("b8-07","2025-08-25",TDM,TB), ("SAME_REGION",1000,30000,1800,32000,15,"2025-08-25","2025-08-27")),
   (O("b8-08","2025-08-25",BD,DN), ("SAME_REGION",1000,30000,1800,32000,15,"2025-08-25","2025-08-27")),
 ]),
 ("B9", D, [
   (O("m1","2025-08-25",A("Không Có","Quận 1","Hồ Chí Minh"),A("Không Có",None,"Hồ Chí Minh")), "UNKNOWN_WARD"),
   (O("m2","2025-08-25",A("Không Có",None,"Hồ Chí Minh"),A("Không Có","Quận 1","Hồ Chí Minh")), "UNKNOWN_NEW_ADDRESS"),
   (O("m3","2025-08-25",A("Thủ Dầu Một",None,"Bình Dương"),SG), "UNKNOWN_NEW_ADDRESS"),
   (O("m4","2025-08-25",A("Phú Cường","Thủ Dầu Một","Hồ Chí Minh"),SG), "UNKNOWN_WARD"),
   (O("m5","2025-08-25",A(None,"Quận 1","Hồ Chí Minh"),SG), "UNKNOWN_WARD"),
   (O("m6","2025-08-25",A(None,None,"Hồ Chí Minh"),SG), "UNKNOWN_NEW_ADDRESS"),
   (O("m7","2025-08-25",A("x",None,"Atlantis"),A("Không Có","Quận 1","Hồ Chí Minh")), "UNKNOWN_PROVINCE"),
   (O("m8","2025-08-25",A("Không Có","Quận 1","Hồ Chí Minh"),SG,"1"), "BAD_WEIGHT"),
   (O("m9","2025-08-25",SG,SG,1000,length_cm=5), "BAD_DIMENSIONS"),
   (O("m10","2025-08-25",HK,A("Không Có","Quận 1","Hồ Chí Minh")), "UNKNOWN_WARD"),
   (O("m11","2025-08-25",HK,A("Không Có",None,"Hồ Chí Minh")), "UNKNOWN_NEW_ADDRESS"),
   (O("m12","2025-08-01",SG,SG), ("LOCAL",1000,10000,0,10000,0,"2025-08-01","2025-08-01")),
   (O("m13","2025-07-31",SG,SG), "MISSING_DISTRICT"),
 ]),
 ("B10", D, [
   (O("n1","2025-06-20",A("P. Bến Nghé","Q.1","TP. Hồ Chí Minh"),A("bến thành","q 1","thành phố  hồ chí minh")), ("LOCAL",1000,10000,200,10000,None,"2025-06-20","2025-06-20")),
   (O("n2","2025-06-20",A(None,"Q. 1","Tp Hồ Chí Minh"),A(None,"Quận 7","HỒ CHÍ MINH")), ("SAME_PROVINCE",1000,20000,400,20000,None,"2025-06-20","2025-06-21")),
   (O("n3","2025-06-20",A("x","y","TP.HCM"),BN), "UNKNOWN_PROVINCE"),
   (O("n4","2025-08-25",A("Sài Gòn",None,"Hồ Chí Minh"),A("Phường Sài Gòn",None,"Thành phố Hồ Chí Minh")), ("LOCAL",1000,10000,600,11000,0,"2025-08-25","2025-08-25")),
   (O("n5","2025-08-25",A("Phường Phú Cường","TP Thủ Dầu Một","Bình Dương"),A("Thủ Dầu Một",None,"TP. Hồ Chí Minh")), ("LOCAL",1000,10000,600,11000,0,"2025-08-25","2025-08-25")),
   (O("n6","2025-08-25",A(" Sài  Gòn ",None,"  Hồ   Chí Minh  "),SG), ("LOCAL",1000,10000,600,11000,0,"2025-08-25","2025-08-25")),
   (O("n7","2025-08-25",A("Thủ Dầu Một","Thủ Dầu Một","Bình Dương"),SG), "UNKNOWN_WARD"),
   (O("n8","2025-06-20",A("Bến Nghé","Q1","Hồ Chí Minh"),BT), ("SAME_PROVINCE",1000,20000,400,20000,None,"2025-06-20","2025-06-21")),
   (O("n9","2025-08-25",A("hải châu",None,"đà nẵng"),A("HẢI CHÂU",None,"ĐÀ NẴNG")), ("LOCAL",1000,10000,600,11000,0,"2025-08-25","2025-08-25")),
 ]),
 ("B11", D, [
   (O("o1","2025-06-21",BN,BT,10000), ("LOCAL",10000,42000,840,43000,None,"2025-06-21","2025-06-21")),
   (O("o2","2025-06-20",BN,BT,10000), ("LOCAL",10000,42000,840,43000,None,"2025-06-20","2025-06-20")),
   (O("o3","2025-06-20",BN,BT,1), ("LOCAL",1,10000,200,10000,None,"2025-06-22","2025-06-22")),
 ]),
]
