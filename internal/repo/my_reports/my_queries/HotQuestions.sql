        SELECT 
            title, 
            view_count, 
            answer_count, 
            vote_count, 
            hot_score 
        FROM question 
        ORDER BY hot_score DESC 
        LIMIT 5