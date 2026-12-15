import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { TooltipProvider } from '@/components/ui/tooltip';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
    withApp: (app) => <TooltipProvider>{app}</TooltipProvider>,
});
