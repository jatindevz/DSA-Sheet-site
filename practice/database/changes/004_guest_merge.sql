-- Keep each conflicting guest note intact, even when the editable note is full.
-- The copies inherit the existing owner policy and are never edited by SaveNote.
ALTER TABLE annotations ADD COLUMN imported_notes text[] NOT NULL DEFAULT '{}';
