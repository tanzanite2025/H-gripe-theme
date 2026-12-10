-- Foreign keys prevent removal while products, child categories or Quick Buy steps reference this category.
DELETE FROM product_categories
WHERE slug = 'carbon-spokes';
