import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';

export default function AdminForm() {
  const { id } = useParams();
  const navigate = useNavigate();
  const isEditing = Boolean(id);

  const [title, setTitle] = useState('');
  const [content, setContent] = useState('');
  const [publishedAt, setPublishedAt] = useState(new Date().toISOString().slice(0, 10));

  useEffect(() => {
    if (isEditing) {
      fetch(`/api/articles/${id}`)
        .then(r => r.json())
        .then(data => {
          setTitle(data.title);
          setContent(data.content);
          if (data.published_at) {
            setPublishedAt(data.published_at.slice(0, 10));
          }
        });
    }
  }, [id, isEditing]);

  const handleSubmit = async (e) => {
    e.preventDefault();
    const url = isEditing ? `/api/articles/${id}` : '/api/articles';
    const method = isEditing ? 'PUT' : 'POST';
    const token = localStorage.getItem('adminToken');

    const res = await fetch(url, {
      method,
      headers: { 
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`
      },
      body: JSON.stringify({ title, content, published_at: new Date(publishedAt).toISOString() })
    });

    if (res.ok) {
      navigate('/admin');
    } else {
      alert('Failed to save article');
    }
  };

  return (
    <div className="admin-form-container">
      <div style={{display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '2rem'}}>
        <h2>{isEditing ? 'Edit Article' : 'New Article'}</h2>
        <Link to="/admin" className="action-link">Cancel</Link>
      </div>
      
      <div className="editor-grid" style={{display: 'grid', gridTemplateColumns: 'minmax(0, 1fr) minmax(0, 1fr)', gap: '2rem'}}>
        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label>Article Title</label>
            <input type="text" value={title} onChange={e => setTitle(e.target.value)} required placeholder="Enter article name..." />
          </div>
          
          <div className="form-group">
            <label>Publishing Date</label>
            <input type="date" value={publishedAt} onChange={e => setPublishedAt(e.target.value)} required />
          </div>

          <div className="form-group">
            <label>Content (Markdown)</label>
            <textarea value={content} onChange={e => setContent(e.target.value)} required placeholder="Write your content here..." />
          </div>

          <button className="btn" type="submit">
            {isEditing ? 'Update Article' : 'Publish Article'}
          </button>
        </form>

        <div className="preview-container">
          <span className="preview-label">Live Preview</span>
          <div className="preview-box markdown-content" style={{maxHeight: '600px', overflowY: 'auto'}}>
            <h1>{title || 'Article Title'}</h1>
            <ReactMarkdown remarkPlugins={[remarkGfm]}>
              {content || 'Start writing to see preview...'}
            </ReactMarkdown>
          </div>
        </div>
      </div>
    </div>
  );
}
