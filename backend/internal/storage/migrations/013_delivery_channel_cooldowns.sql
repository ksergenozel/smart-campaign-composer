CREATE TABLE delivery_channel_cooldowns (
    channel text PRIMARY KEY CHECK (channel IN ('sms', 'email')),
    blocked_until timestamptz NOT NULL
);
