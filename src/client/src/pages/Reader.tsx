import React, { useEffect, useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import { getBookDetail } from '../services/api';
import type { Book } from '../types';
import { ArrowLeft } from 'lucide-react';
import '../styles/Reader.css';

const Reader: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const [book, setBook] = useState<Book | null>(null);
  const [content, setContent] = useState<string>('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      if (!id) return;
      
      try {
        setLoading(true);
        // Fetch book metadata
        const bookResponse = await getBookDetail(id);
        setBook(bookResponse.book);

        if (bookResponse.book.txt) {
          // Fetch text content
          const textResponse = await fetch(bookResponse.book.txt);
          if (!textResponse.ok) throw new Error('Failed to load text content');
          const text = await textResponse.text();
          setContent(text);
        } else {
          setError('No text content available for this book.');
        }
      } catch (err) {
        console.error(err);
        setError('Failed to load book content.');
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, [id]);

  if (loading) return <div className="reader-loading">Loading book content...</div>;
  if (error) return <div className="reader-error">{error}</div>;
  if (!book) return <div className="reader-error">Book not found</div>;

  return (
    <div className="reader-container">
      <div className="reader-header">
        <Link to={`/book/${book.id}`} className="reader-back-btn">
          <ArrowLeft size={20} /> Back to Details
        </Link>
        <h1 className="reader-title">{book.title}</h1>
        <p className="reader-author">by {book.author || "Unknown Author"}</p>
      </div>
      
      <div className="reader-content">
        {content}
      </div>
    </div>
  );
};

export default Reader;
