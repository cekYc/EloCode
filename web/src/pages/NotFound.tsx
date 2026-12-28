import { Link } from 'react-router-dom';
import { Empty } from '../components/States';

export default function NotFound() {
  return <Empty title="Page not found"><Link to="/arena" className="button">Go to the arena</Link></Empty>;
}
