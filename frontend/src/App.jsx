import { BrowserRouter, Routes, Route, Link, Outlet } from 'react-router-dom';
import Home from './pages/Home';
import Article from './pages/Article';
import Login from './pages/Login';
import AdminDashboard from './pages/AdminDashboard';
import AdminForm from './pages/AdminForm';

function Layout() {
  return (
    <div className="container">
      <header className="header">
        <h1><Link to="/">Personal Blog</Link></h1>
        <Link to="/admin" className="action-link">Admin Area</Link>
      </header>
      <main>
        <Outlet />
      </main>
    </div>
  );
}

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout />}>
          <Route index element={<Home />} />
          <Route path="article/:id" element={<Article />} />
          <Route path="login" element={<Login />} />
          <Route path="admin" element={<AdminDashboard />} />
          <Route path="admin/new" element={<AdminForm />} />
          <Route path="admin/edit/:id" element={<AdminForm />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}
export default App;
