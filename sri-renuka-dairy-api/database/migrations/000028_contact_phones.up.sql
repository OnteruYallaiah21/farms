ALTER TABLE operating_bills
    ADD COLUMN vendor_phone VARCHAR(20);

COMMENT ON COLUMN operating_bills.vendor_phone IS 'Optional vendor contact phone digits';
