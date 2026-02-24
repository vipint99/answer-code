SELECT
    u.display_name AS "Name",
    COUNT(q.id) FILTER (WHERE q.created_at >= NOW() - INTERVAL '1 day') AS "Daily",
    COUNT(q.id) FILTER (WHERE q.created_at >= NOW() - INTERVAL '7 days') AS "Weekly",
    COUNT(q.id) FILTER (WHERE q.created_at >= NOW() - INTERVAL '30 days') AS "Monthly",
    COUNT(q.id) AS "Total"
FROM "user" u
JOIN question q ON u.id = q.user_id
GROUP BY u.id, u.display_name
ORDER BY "Monthly" DESC
LIMIT 20;