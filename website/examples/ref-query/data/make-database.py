# Writes shop.sqlite, the database the Query file reads. Run it from this folder.
import sqlite3

db = sqlite3.connect("shop.sqlite")
db.execute("DROP TABLE IF EXISTS products")
db.execute("CREATE TABLE products (position INTEGER, slug TEXT, name TEXT, price REAL, badge TEXT)")
db.executemany("INSERT INTO products VALUES (?, ?, ?, ?, ?)", [
    (2, "clay-mug", "Clay Mug", 18, "New"),
    (1, "oak-stool", "Oak Stool", 129, None),
    (3, "linen-towel", "Linen Towel", 9.5, None),
])
db.commit()
db.close()
