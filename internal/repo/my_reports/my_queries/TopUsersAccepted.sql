SELECT
    u.display_name AS "Name",
    COUNT(a.id) FILTER (WHERE q.created_at >= NOW() - INTERVAL '7 days') AS "Weekly",
    COUNT(a.id) FILTER (WHERE q.created_at >= NOW() - INTERVAL '30 days') AS "Monthly",
    COUNT(a.id) AS "Total"
FROM "user" u
JOIN "answer" a ON u.id = a.user_id
JOIN "question" q ON a.id = q.accepted_answer_id
GROUP BY u.id, u.display_name
ORDER BY "Monthly" DESC
LIMIT 20;