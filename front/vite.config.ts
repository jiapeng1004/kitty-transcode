import {defineConfig, loadEnv} from 'vite'
import react from '@vitejs/plugin-react-swc'


// https://vitejs.dev/config/
export default defineConfig(({command, mode}) => {
    const env = loadEnv(mode, './')
    console.log(env)
    return {
        plugins: [react()],
        server: {
            host: env.VITE_HOST || 'localhost',
            port: 5173,
            proxy: {
                '/api': {
                    target: env.VITE_API_TARGET || env.VITE_HOST,
                    changeOrigin: true,
                },
            },
        },
    }
})
