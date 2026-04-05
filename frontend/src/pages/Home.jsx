import { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';

export default function Home() {
  const [articles, setArticles] = useState([]);

  useEffect(() => {
    fetch('/api/articles')
      .then(r => r.json())
      .then(data => setArticles(data || []))
      .catch(console.error);
  }, []);

  return (
    <div>
      {articles.length === 0 ? <p>No articles found. Check back later!</p> : null}
      {articles.map(a => (
        <div key={a.id} className="article-item">
          <div>
             <Link to={`/article/${a.id}`}><h2 className="article-title">{a.title}</h2></Link>
             <div className="article-date">
               {new Date(a.published_at).toLocaleDateString(undefined, { 
                 year: 'numeric', month: 'long', day: 'numeric' 
               })}
             </div>
          </div>
        </div>
      ))}
    </div>
  );
}
