import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';

export default function Article() {
  const { id } = useParams();
  const [article, setArticle] = useState(null);

  useEffect(() => {
    fetch(`/api/articles/${id}`)
      .then(r => r.json())
      .then(data => setArticle(data))
      .catch(console.error);
  }, [id]);

  if (!article) return <div className="loading">Loading...</div>;

  return (
    <div className="article-container">
      <h1 className="article-detail-title">{article.title}</h1>
      <div className="article-date">
         {new Date(article.published_at).toLocaleDateString(undefined, { 
           year: 'numeric', month: 'long', day: 'numeric' 
         })}
      </div>
      <div className="markdown-content">
        <ReactMarkdown remarkPlugins={[remarkGfm]}>
          {article.content}
        </ReactMarkdown>
      </div>
      <br/>
      <Link to="/">&larr; Back to Home</Link>
    </div>
  );
}
