CREATE TABLE curricula (
 code text PRIMARY KEY, name text NOT NULL, ordinal int NOT NULL UNIQUE
);
INSERT INTO curricula VALUES
 ('revision','Revision 50',1), ('striver','Striver’s SDE Sheet',2),
 ('babbar','Love Babbar 450',3), ('patterns','DSA Patterns',4);

-- A placement refers to a shared exercise. It never owns progress or notes.
CREATE TABLE placements (
 sheet text NOT NULL REFERENCES curricula, position int NOT NULL CHECK(position>0),
 section text NOT NULL, label text NOT NULL, item uuid NOT NULL REFERENCES exercises,
 PRIMARY KEY(sheet,position)
);
CREATE INDEX ON placements(item,sheet);
CREATE INDEX ON placements(sheet,section,position);
ALTER TABLE plans ADD COLUMN sheet text REFERENCES curricula;
ALTER TABLE plans ADD COLUMN section text NOT NULL DEFAULT '';
ALTER TABLE exercises ADD COLUMN sheet_only boolean NOT NULL DEFAULT false;
GRANT SELECT ON curricula,placements TO study_app;
