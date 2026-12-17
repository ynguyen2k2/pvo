export const prototypePreview = import.meta.env.MODE === 'pages-preview';
export const pagesPreview = prototypePreview || import.meta.env.MODE === 'workspace-preview';
