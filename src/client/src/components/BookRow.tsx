import React, { useRef } from 'react';
import type { Book } from '../types';
import BookCard from './BookCard';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import '../styles/BookRow.css';

interface BookRowProps {
  title: string;
  books: Book[];
}

const BookRow: React.FC<BookRowProps> = ({ title, books }) => {
  const rowRef = useRef<HTMLDivElement>(null);

  const scroll = (direction: 'left' | 'right') => {
    if (rowRef.current) {
      const { scrollLeft, clientWidth } = rowRef.current;
      const scrollTo = direction === 'left' 
        ? scrollLeft - clientWidth / 2 
        : scrollLeft + clientWidth / 2;
      
      rowRef.current.scrollTo({ left: scrollTo, behavior: 'smooth' });
    }
  };

  if (books.length === 0) return null;

  return (
    <div className="book-row-container">
      <h2 className="row-title">{title}</h2>
      <div className="row-wrapper">
        <button className="row-arrow left" onClick={() => scroll('left')} aria-label="Scroll Left">
          <ChevronLeft size={40} />
        </button>
        
        <div className="book-row" ref={rowRef}>
          {books.map((book) => (
            <div key={book.id} className="row-item">
              <BookCard book={book} />
            </div>
          ))}
        </div>
        
        <button className="row-arrow right" onClick={() => scroll('right')} aria-label="Scroll Right">
          <ChevronRight size={40} />
        </button>
      </div>
    </div>
  );
};

export default BookRow;
