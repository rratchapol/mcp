DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'notes_title_length'
    ) THEN
        ALTER TABLE notes
            ADD CONSTRAINT notes_title_length
            CHECK (char_length(title) <= 200);
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'notes_content_length'
    ) THEN
        ALTER TABLE notes
            ADD CONSTRAINT notes_content_length
            CHECK (char_length(content) <= 10000);
    END IF;
END
$$;
