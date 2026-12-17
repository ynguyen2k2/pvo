import { createRoot } from 'react-dom/client';
import { BrowserRouter, HashRouter } from 'react-router';
import { App } from './app/App';
import { pagesPreview } from './app/runtime';
import { WorkspaceRoutes } from './app/WorkspaceRoutes';
import { loadPreferences, PreferencesProvider } from './features/preferences/preferences';
import './styles/global.css';

document.documentElement.dataset.theme = loadPreferences().theme;
const app = pagesPreview
  ? <HashRouter><WorkspaceRoutes /></HashRouter>
  : <BrowserRouter><App /></BrowserRouter>;

createRoot(document.getElementById('root')!).render(<PreferencesProvider>{app}</PreferencesProvider>);
