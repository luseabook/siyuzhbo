-- Add total_amount column to order_items table
-- This column stores the total amount for each order item (price * quantity)

-- Add the column
ALTER TABLE order_items ADD COLUMN IF NOT EXISTS total_amount DECIMAL(12, 2) DEFAULT 0;

-- Update existing records to calculate total_amount from price * quantity
UPDATE order_items SET total_amount = price * quantity WHERE total_amount = 0 OR total_amount IS NULL;

-- Create index for better query performance
CREATE INDEX IF NOT EXISTS idx_order_items_total_amount ON order_items(total_amount);
