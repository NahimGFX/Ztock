import React from 'react';
import { createRoot } from 'react-dom/client';
import { MantineProvider } from '@mantine/core';
import '@mantine/core/styles.css';
import './styles.css';
import App from './App';
createRoot(document.getElementById('root')!).render(<React.StrictMode><MantineProvider theme={{primaryColor:'blue',fontFamily:'Inter, Segoe UI, sans-serif',defaultRadius:'md'}}><App /></MantineProvider></React.StrictMode>);
