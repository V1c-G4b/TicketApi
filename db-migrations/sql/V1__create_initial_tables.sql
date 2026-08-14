CREATE TABLE ticket_purchases (
                                  id UUID PRIMARY KEY,
                                  event_id VARCHAR(100) NOT NULL,
                                  user_id VARCHAR(100) NOT NULL,
                                  seat_id VARCHAR(50) NOT NULL,
                                  status VARCHAR(20) NOT NULL,
                                  created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX uq_ticket_event_seat_active
    ON ticket_purchases (event_id, seat_id)
    WHERE status NOT IN ('CANCELLED', 'FAILED', 'REFUNDED');