import React, { useEffect, useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import { getBookDetail } from '../services/api';
import type { Book } from '../types';
import BookCard from '../components/BookCard';
import LoadingSpinner from '../components/LoadingSpinner';
import ErrorMessage from '../components/ErrorMessage';
import '../styles/BookDetail.css';

const BookDetail: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const [book, setBook] = useState<Book | null>(null);
  const [recommendations, setRecommendations] = useState<Book[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchDetail = async () => {
      if (!id) return;
      
      setLoading(true);
      setError(null);
      try {

        const response = await getBookDetail(id);
        setBook(response.book);
        setRecommendations(response.recommendations);
      } catch (err) {
        setError('Failed to load book details.');
        console.error(err);
      } finally {
        setLoading(false);
      }
    };

    fetchDetail();
  }, [id]);

  if (loading) return <LoadingSpinner />;
  if (error) return <ErrorMessage message={error} />;
  if (!book) return <ErrorMessage message="Book not found." />;

  return (
    <div className="container book-detail-page">
      <div className="book-detail-header">
        <div className="book-cover-container">
          <img src={book.cover} alt={book.title} className="book-detail-cover" />
        </div>
        <div className="book-info">
          <h1 className="book-detail-title">{book.title}</h1>
          <p className="book-detail-author">by {book.author || "Unknown Author"}</p>
          {book.synopsis && (
            <div className="book-synopsis">
              <h3>Synopsis</h3>
              <p>{book.synopsis}</p>
            </div>
          )}
          {book.txt && (
             <div className="book-actions">
               <Link to={`/read/${book.id}`} className="btn btn-primary">
                 Read Book
               </Link>
             </div>
          )}
        </div>
      </div>

      {recommendations.length > 0 && (
        <div className="recommendations-section">
          <h2>Recommended Books</h2>
          <div className="book-grid">
            {recommendations.map((recBook) => (
              <BookCard key={recBook.id} book={recBook} />
            ))}
          </div>
        </div>
      )}
    </div>
  );
};

export default BookDetail;
