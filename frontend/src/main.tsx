import { createRoot } from 'react-dom/client';
import { BrowserRouter, HashRouter } from 'react-router';
import { App } from './app/App';
import { pagesPreview, prototypePreview } from './app/runtime';
import { WorkspaceRoutes } from './app/WorkspaceRoutes';
import './styles/global.css';

const app = prototypePreview
  ? <iframe className="prototype-frame" title="PVO prototype" src={import.meta.env.BASE_URL + 'prototype/index.html'} />
  : pagesPreview
    ? <HashRouter><WorkspaceRoutes /></HashRouter>
    : <BrowserRouter><App /></BrowserRouter>;

createRoot(document.getElementById('root')!).render(app);
