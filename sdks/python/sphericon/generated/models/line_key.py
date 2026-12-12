from enum import Enum

class LineKey(str, Enum):
    Product_id = "product_id",
    Sku = "sku",
    Name = "name",
    Category = "category",
    Brand = "brand",
    Variant = "variant",
    Quantity = "quantity",
    Price = "price",

