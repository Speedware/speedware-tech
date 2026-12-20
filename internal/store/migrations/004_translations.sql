CREATE TABLE translations (
  lang text NOT NULL,
  source_hash text NOT NULL,
  text text NOT NULL,
  PRIMARY KEY (lang, source_hash)
);

INSERT INTO translations (lang, source_hash, text)
SELECT item.key, encode(sha256(convert_to(source.value->>'ru', 'UTF8')), 'hex'), item.value
FROM (
  SELECT description AS value FROM software
  UNION ALL SELECT value->'text' FROM settings WHERE key = 'banner'
  UNION ALL SELECT value->'linkText' FROM settings WHERE key = 'banner'
) AS source, jsonb_each_text(source.value) AS item
WHERE source.value->>'ru' <> '' AND item.key <> 'ru' AND item.value <> ''
ON CONFLICT DO NOTHING;

ALTER TABLE software ALTER COLUMN description DROP DEFAULT;
ALTER TABLE software ALTER COLUMN description TYPE text USING coalesce(nullif(description->>'ru', ''), description->>'en', '');
ALTER TABLE software ALTER COLUMN description SET DEFAULT '';

UPDATE settings SET value = value || jsonb_build_object(
  'text', coalesce(nullif(value->'text'->>'ru', ''), value->'text'->>'en', ''),
  'linkText', coalesce(nullif(value->'linkText'->>'ru', ''), value->'linkText'->>'en', '')
) WHERE key = 'banner';
