-- NULL identifies holds created before the gift deduction was recorded.
ALTER TABLE online_principal_refund_holds
    ADD COLUMN gift_deducted NUMERIC(20,8);
