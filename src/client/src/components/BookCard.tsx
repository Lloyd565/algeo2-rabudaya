import React from 'react';
import { Link } from 'react-router-dom';
import type { Book } from '../types';
import '../styles/BookCard.css';
import placeholderImg from '../assets/placeholder.png';

interface BookCardProps {
  book: Book;
}

const BookCard: React.FC<BookCardProps> = ({ book }) => {
  return (
    <Link to={`/book/${book.id}`} className="book-card">
      <div className="book-card-image">
        <img 
          src={book.cover || placeholderImg} 
          alt={book.title}
          loading="lazy"
          onError={(e) => {
            (e.target as HTMLImageElement).src = placeholderImg;
          }}
        />
      </div>
      <div className="book-card-content">
        <h3 className="book-card-title" title={book.title}>{book.title}</h3>
        <p className="book-card-author">{book.author || "Unknown Author"}</p>
      </div>
    </Link>
  );
};

export default BookCard;
