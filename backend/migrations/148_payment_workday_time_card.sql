-- Workday card counts Monday-Friday business days instead of continuous hours.
-- The user_bonus_credits metadata field is used by balance queries to make
-- workday-card credit inactive on weekends.

UPDATE settings
SET value = '[
  {"id":"day-100","name":"日卡","description":"20 元到账 100 刀，24 小时有效","price":20,"credit_amount":100,"product_name":"芋圆 AI 日卡","enabled":true,"sort_order":10,"validity_hours":24},
  {"id":"workday-600","name":"工作日卡","description":"88 元到账 600 刀，5 个工作日有效","price":88,"credit_amount":600,"product_name":"芋圆 AI 工作日卡","enabled":true,"sort_order":15,"validity_business_days":5},
  {"id":"week-888","name":"周卡","description":"120 元到账 888 刀，7 天有效","price":120,"credit_amount":888,"product_name":"芋圆 AI 周卡","enabled":true,"sort_order":20,"validity_hours":168},
  {"id":"month-3500","name":"月卡","description":"500 元到账 3500 刀，1 个月有效","price":500,"credit_amount":3500,"product_name":"芋圆 AI 月卡","enabled":true,"sort_order":30,"validity_months":1}
]',
    updated_at = NOW()
WHERE key = 'PAYMENT_BALANCE_RECHARGE_PACKAGES';
