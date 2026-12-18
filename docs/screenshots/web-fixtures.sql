-- Screenshot fixtures for the seeded account (user 1, studying Spanish), on a
-- throwaway database: the lessons, book, words and reviews docs/screenshots/web.mjs opens.
begin;

insert into courses (id, user_id, language, title, author, created_at, updated_at) values
  (1, 1, 'es', 'Cuentos del valle', 'OpenLingQ', now() - interval '6 days', now() - interval '6 days');

insert into lessons (id, user_id, course_id, position, language, title, kind, status, error, source_url, youtube_id, opened_at, completed_at, created_at, updated_at) values
  (2, 1, null, 0, 'es', 'Las bibliotecas abren de noche', 'article', 'ready', null, 'https://example.org/bibliotecas-de-noche', null, now() - interval '2 days', null, now() - interval '5 days', now() - interval '5 days'),
  (3, 1, null, 0, 'es', 'Un conejo en el bosque', 'youtube', 'ready', null, 'https://www.youtube.com/watch?v=aqz-KE-bpKQ', 'aqz-KE-bpKQ', now() - interval '1 day', null, now() - interval '4 days', now() - interval '4 days'),
  (7, 1, null, 0, 'es', 'Entrevista en la radio', 'audio', 'failed', 'The transcription service returned an error: the recording has no speech it can hear.', null, null, null, null, now() - interval '3 days', now() - interval '3 days'),
  (19, 1, null, 0, 'es', 'Un día en la sierra', 'text', 'ready', null, null, null, now() - interval '1 hour', null, now() - interval '1 day', now() - interval '1 day'),
  (20, 1, 1, 1, 'es', 'Capítulo 1: La casa del río', 'book', 'ready', null, null, null, now() - interval '6 days', now() - interval '6 days', now() - interval '6 days', now() - interval '6 days'),
  (21, 1, 1, 2, 'es', 'Capítulo 2: El puente viejo', 'book', 'ready', null, null, null, null, null, now() - interval '6 days', now() - interval '6 days'),
  (22, 1, 1, 3, 'es', 'Capítulo 3: La feria del pueblo', 'book', 'ready', null, null, null, null, null, now() - interval '6 days', now() - interval '6 days');

insert into sentences (lesson_id, position, paragraph, text, start_ms, end_ms) values
  (2, 0, 0, 'En varias ciudades, las bibliotecas abren ahora hasta medianoche.', null, null),
  (2, 1, 0, 'Estudiantes, vecinos y trabajadores del turno de tarde llenan las salas de lectura.', null, null),
  (2, 2, 1, '«Mucha gente no puede venir por la mañana», explica una bibliotecaria.', null, null),
  (2, 3, 1, 'El horario nuevo empezó como una prueba, pero ya es parte de la vida del barrio.', null, null),
  (3, 0, 0, 'Un conejo grande sale de su casa en el bosque.', 0, 4000),
  (3, 1, 0, 'Hace sol y los pájaros cantan.', 4000, 7500),
  (3, 2, 0, 'Tres animales pequeños lo miran desde un árbol.', 7500, 11500),
  (3, 3, 0, 'No parecen muy amables.', 11500, 14000),
  (19, 0, 0, 'El sábado por la mañana tomamos el tren hacia la sierra.', null, null),
  (19, 1, 0, 'El viaje fue rápido y tranquilo, y desde la ventana vimos pueblos blancos y campos verdes.', null, null),
  (19, 2, 1, 'En la estación nos esperaba un guía con un mapa de los caminos.', null, null),
  (19, 3, 1, 'Subimos despacio durante dos horas, entre pinos y rocas grises.', null, null),
  (19, 4, 2, 'Al final del camino llegamos a un mirador.', null, null),
  (19, 5, 2, 'Desde allí se veía todo el valle, con el río brillando al sol.', null, null),
  (19, 6, 2, 'Comimos pan, queso y fruta, y descansamos un rato en silencio.', null, null),
  (19, 7, 3, 'Por la tarde bajamos por otro camino, cansados pero contentos.', null, null),
  (20, 0, 0, 'La casa del río era pequeña y antigua.', null, null),
  (20, 1, 0, 'Mi abuela vivía allí con dos gatos y muchos libros.', null, null),
  (21, 0, 0, 'Para llegar al pueblo había que cruzar un puente viejo de piedra.', null, null),
  (21, 1, 0, 'Cada mañana, mi abuela lo cruzaba con su cesta vacía.', null, null),
  (21, 2, 1, 'Cada tarde volvía con la cesta llena de pan, fruta y noticias.', null, null),
  (22, 0, 0, 'En septiembre llegaba la feria del pueblo.', null, null),
  (22, 1, 0, 'Había música en la plaza hasta muy tarde.', null, null);

insert into terms (user_id, language, text, status, meaning, srs_interval, srs_reps, due_at, last_reviewed_at, known_at, created_at, updated_at) values
  (1, 'es', 'mirador', 'learning', 'viewpoint, lookout', 1, 1, now() - interval '1 hour', now() - interval '1 day', null, now() - interval '2 days', now() - interval '1 day'),
  (1, 'es', 'rápido', 'learning', 'fast, quick', 1, 1, now() - interval '2 hours', now() - interval '1 day', null, now() - interval '2 days', now() - interval '1 day'),
  (1, 'es', 'valle', 'learning', 'valley', 0, 0, now() - interval '3 hours', null, null, now() - interval '2 days', now() - interval '2 days'),
  (1, 'es', 'camino', 'learning', 'path, way', 0, 0, now() - interval '3 hours', null, null, now() - interval '2 days', now() - interval '2 days'),
  (1, 'es', 'pinos', 'learning', 'pines', 2, 2, now() + interval '2 days', now() - interval '1 day', null, now() - interval '3 days', now() - interval '1 day'),
  (1, 'es', 'brillando', 'learning', 'shining', 0, 0, now() - interval '1 hour', null, null, now() - interval '1 day', now() - interval '1 day'),
  (1, 'es', 'despacio', 'learning', 'slowly', 0, 0, now() - interval '1 hour', null, null, now() - interval '1 day', now() - interval '1 day'),
  (1, 'es', 'guía', 'learning', 'guide', 3, 2, now() + interval '3 days', now() - interval '2 days', null, now() - interval '4 days', now() - interval '2 days'),
  (1, 'es', 'cansados', 'learning', 'tired', 0, 0, now() - interval '1 hour', null, null, now() - interval '1 day', now() - interval '1 day'),
  (1, 'es', 'puente', 'learning', 'bridge', 1, 1, now() + interval '1 day', now() - interval '1 day', null, now() - interval '5 days', now() - interval '1 day');

insert into terms (user_id, language, text, status, created_at, updated_at, known_at)
select 1, 'es', w, 'known', now() - interval '5 days', now() - interval '5 days', now() - interval '5 days'
from unnest(array['el','la','de','por','y','un','una','en','con','los','las','fue','nos','al','del','se','todo','pan','queso','fruta','casa','río','mi','sol','tarde','mañana','sábado','dos','horas','era']) as w;

select setval('lessons_id_seq', (select max(id) from lessons));
select setval('courses_id_seq', (select max(id) from courses));
commit;
