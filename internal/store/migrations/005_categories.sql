CREATE TABLE categories (
  id serial PRIMARY KEY,
  slug text NOT NULL UNIQUE,
  name text NOT NULL,
  text text NOT NULL DEFAULT '',
  icon text NOT NULL DEFAULT 'folder'
);

CREATE UNIQUE INDEX categories_name_idx ON categories (lower(name));

INSERT INTO categories (slug, name, text, icon) VALUES
  ('office', 'Офис', 'Документы, таблицы, презентации', 'office'),
  ('design', 'Дизайн', 'Графика, фото, интерфейсы', 'design'),
  ('engineering', 'Проектирование', 'CAD, чертежи, 3D-модели', 'engineering'),
  ('development', 'Программирование', 'Редакторы, среды, инструменты', 'development');

INSERT INTO translations (lang, source_hash, text)
SELECT lang, encode(sha256(convert_to(source, 'UTF8')), 'hex'), text
FROM (VALUES
  ('en', 'Офис', 'Office'),
  ('en', 'Документы, таблицы, презентации', 'Documents, spreadsheets, slides'),
  ('en', 'Дизайн', 'Design'),
  ('en', 'Графика, фото, интерфейсы', 'Graphics, photos, interfaces'),
  ('en', 'Проектирование', 'Engineering'),
  ('en', 'CAD, чертежи, 3D-модели', 'CAD, drawings, 3D models'),
  ('en', 'Программирование', 'Programming'),
  ('en', 'Редакторы, среды, инструменты', 'Editors, environments, tools'),
  ('de', 'Офис', 'Büro'),
  ('de', 'Документы, таблицы, презентации', 'Dokumente, Tabellen, Präsentationen'),
  ('de', 'Дизайн', 'Design'),
  ('de', 'Графика, фото, интерфейсы', 'Grafik, Fotos, Oberflächen'),
  ('de', 'Проектирование', 'Konstruktion'),
  ('de', 'CAD, чертежи, 3D-модели', 'CAD, Zeichnungen, 3D-Modelle'),
  ('de', 'Программирование', 'Programmierung'),
  ('de', 'Редакторы, среды, инструменты', 'Editoren, Umgebungen, Werkzeuge'),
  ('it', 'Офис', 'Ufficio'),
  ('it', 'Документы, таблицы, презентации', 'Documenti, fogli, presentazioni'),
  ('it', 'Дизайн', 'Design'),
  ('it', 'Графика, фото, интерфейсы', 'Grafica, foto, interfacce'),
  ('it', 'Проектирование', 'Progettazione'),
  ('it', 'CAD, чертежи, 3D-модели', 'CAD, disegni, modelli 3D'),
  ('it', 'Программирование', 'Programmazione'),
  ('it', 'Редакторы, среды, инструменты', 'Editor, ambienti, strumenti')
) AS seed (lang, source, text)
ON CONFLICT DO NOTHING;
