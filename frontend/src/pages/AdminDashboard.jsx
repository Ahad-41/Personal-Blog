import { useState, useEffect } from 'react';
import { Link, useNavigate } from 'react-router-dom';

export default function AdminDashboard() {
  const [articles, setArticles] = useState([]);
  const navigate = useNavigate();

  useEffect(() => {
    const token = localStorage.getItem('adminToken');
    fetch('/api/auth/me', {
      headers: { 'Authorization': `Bearer ${token}` }
    })
      .then(r => {
        if (!r.ok) throw new Error('Unauthorized');
      })
      .catch(() => navigate('/login'));
      
    fetchArticles();
  }, [navigate]);

  const fetchArticles = () => {
    fetch('/api/articles')
      .then(r => r.json())
      .then(data => setArticles(data || []));
  };

  const handleDelete = async (id) => {
    if (window.confirm('Are you sure you want to delete this article?')) {
      const token = localStorage.getItem('adminToken');
      const res = await fetch(`/api/articles/${id}`, { 
        method: 'DELETE',
        headers: { 'Authorization': `Bearer ${token}` }
      });
      if (res.ok) {
        fetchArticles();
      } else {
        alert('Failed to delete');
      }
    }
  };

  return (
    <div>
      <div style={{display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '2rem'}}>
        <h2>Admin Dashboard</h2>
        <Link to="/admin/new" className="btn">+ New Article</Link>
      </div>

      {articles.length === 0 ? <p>No articles yet.</p> : null}
      
      {articles.map(a => (
        <div key={a.id} className="article-item">
          <div>
             <h3 className="article-title">{a.title}</h3>
          </div>
          <div className="actions">
             <Link to={`/admin/edit/${a.id}`} className="action-link">Edit</Link>
             <button className="action-link danger" style={{background:'none', border:'none', fontFamily:'inherit'}} onClick={() => handleDelete(a.id)}>Delete</button>
          </div>
        </div>
      ))}
    </div>
  );
}
