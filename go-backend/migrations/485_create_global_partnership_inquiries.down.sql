DELETE FROM outbox_events
WHERE event_type = 'global_partnership_inquiry.email_delivery_requested'
  AND aggregate_type = 'global_partnership_inquiry';

DROP TABLE IF EXISTS global_partnership_inquiries;
