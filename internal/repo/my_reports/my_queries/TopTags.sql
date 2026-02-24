SELECT
    t.display_name AS tag_name,
    COUNT(tr.object_id) AS question_count
FROM tag t
JOIN tag_rel tr ON t.id = tr.tag_id
GROUP BY t.id, t.display_name
ORDER BY question_count DESC;