import React, { useEffect, useState } from 'react';
import { useParams, Link, useNavigate } from 'react-router-dom';
import { getBookDetail } from '../services/api';
import type { Book } from '../types';
import BookRow from '../components/BookRow';
import LoadingSpinner from '../components/LoadingSpinner';
import ErrorMessage from '../components/ErrorMessage';
import { ArrowLeft, BookOpen, User } from 'lucide-react';
import '../styles/BookDetail.css';

const BookDetail: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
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
    <div className="book-detail-page">
      {/* Backdrop Image */}
      <div 
        className="book-backdrop" 
        style={{ backgroundImage: `url(${book.cover})` }} 
      />
      <div className="book-backdrop-overlay" />

      <div className="container relative z-10">
        <button onClick={() => navigate(-1)} className="back-button">
          <ArrowLeft size={20} /> Back
        </button>

        <div className="book-detail-content">
          <div className="book-cover-section">
            <div className="book-cover-wrapper">
              <img src={book.cover} alt={book.title} className="book-detail-cover" />
            </div>
          </div>

          <div className="book-info-section">
            <h1 className="book-detail-title">{book.title}</h1>
            
            <div className="book-meta">
              <div className="meta-item">
                <User size={18} />
                <span>{book.author || "Unknown Author"}</span>
              </div>
            </div>

            {book.synopsis && (
              <div className="book-synopsis">
                <h3>Synopsis</h3>
                <p>{book.synopsis}</p>
              </div>
            )}

            <div className="book-actions">
              {book.txt && (
                <Link to={`/read/${book.id}`} className="btn btn-primary btn-lg btn-read">
                  <BookOpen size={20} />
                  Start Reading
                </Link>
              )}
            </div>
          </div>
        </div>

        {recommendations.length > 0 && (
          <div className="recommendations-section">
            <BookRow title="You Might Also Like" books={recommendations} />
          </div>
        )}
      </div>
    </div>
  );
};

export default BookDetail;
