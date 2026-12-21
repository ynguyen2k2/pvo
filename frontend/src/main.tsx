import { createRoot } from 'react-dom/client';
import { BrowserRouter, HashRouter } from 'react-router';
import { App } from './app/App';
import { pagesPreview } from './app/runtime';
import { createAppStore } from './app/store';
import { WorkspaceRoutes } from './app/WorkspaceRoutes';
import { loadPreferences } from './features/preferences/preferences-state';
import './styles/global.css';

document.documentElement.dataset.theme = loadPreferences().theme;
const app = pagesPreview
  ? <HashRouter><WorkspaceRoutes store={createAppStore()} /></HashRouter>
  : <BrowserRouter><App /></BrowserRouter>;

createRoot(document.getElementById('root')!).render(app);
