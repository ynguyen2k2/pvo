import { createRoot } from 'react-dom/client';
import { BrowserRouter, HashRouter } from 'react-router';
import { App } from './app/App';
import { pagesPreview } from './app/runtime';
import { WorkspaceRoutes } from './app/WorkspaceRoutes';
import './styles/global.css';

createRoot(document.getElementById('root')!).render(
  pagesPreview
    ? <HashRouter><WorkspaceRoutes /></HashRouter>
    : <BrowserRouter><App /></BrowserRouter>,
);
