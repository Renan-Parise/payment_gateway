-- Remove foreign key from payments first
ALTER TABLE payments DROP CONSTRAINT IF EXISTS fk_payments_subscription;

-- Drop tables in reverse order
DROP TABLE IF EXISTS webhook_endpoints;
DROP TABLE IF EXISTS outbound_webhooks;
DROP TABLE IF EXISTS outbox;
DROP TABLE IF EXISTS webhook_events;
DROP TABLE IF EXISTS subscriptions;
