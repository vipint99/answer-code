SELECT
    u.display_name AS "Name",
    COUNT(a.id) FILTER (WHERE a.created_at >= NOW() - INTERVAL '1 day') AS "Daily",
    COUNT(a.id) FILTER (WHERE a.created_at >= NOW() - INTERVAL '7 days') AS "Weekly",
    COUNT(a.id) FILTER (WHERE a.created_at >= NOW() - INTERVAL '30 days') AS "Monthly",
    COUNT(a.id) AS "Total"
FROM "user" u
JOIN "answer" a ON u.id = a.user_id
GROUP BY u.id, u.display_name
ORDER BY "Monthly" DESC
LIMIT 20;