import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    title: (title) => (title ? `${title} · LabWeb` : 'LabWeb'),
    serverHead: true,
    progress: {
        color: '#0E4D45',
    },
});
