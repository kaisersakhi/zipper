import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    title: (title) => (title ? `${title} - Zipper` : 'Zipper'),
    progress: {
        color: '#7046b0',
    },
});
