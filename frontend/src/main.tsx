import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import '@xyflow/react/dist/style.css';
import 'antd/dist/reset.css';
import './index.css';
import App from './App';

/**
 * 挂载 TrustMesh 前端控制台入口。
 */
function bootstrap() {
  const root = document.getElementById('root');
  if (!root) {
    throw new Error('Missing root element');
  }
  createRoot(root).render(
    <StrictMode>
      <App />
    </StrictMode>,
  );
}

bootstrap();
