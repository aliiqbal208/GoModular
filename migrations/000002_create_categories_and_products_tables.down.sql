-- Drop products table
DROP TRIGGER IF EXISTS trigger_update_products_updated_at ON products;
DROP FUNCTION IF EXISTS update_products_updated_at();
DROP TABLE IF EXISTS products;

-- Drop categories table
DROP TRIGGER IF EXISTS trigger_update_categories_updated_at ON categories;
DROP FUNCTION IF EXISTS update_categories_updated_at();
DROP TABLE IF EXISTS categories;
