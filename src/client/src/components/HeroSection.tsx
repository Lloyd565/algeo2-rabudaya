import React from 'react';
import { Link } from 'react-router-dom';
import type { Book } from '../types';
import { Info, Play } from 'lucide-react';
import '../styles/HeroSection.css';
import placeholderImg from '../assets/placeholder.png';

interface HeroSectionProps {
  book: Book;
}

const HeroSection: React.FC<HeroSectionProps> = ({ book }) => {
  return (
    <div className="hero-container">
      <div className="hero-content">
        <div className="hero-text">
          <h1 className="hero-title">{book.title}</h1>
          <p className="hero-synopsis">
            {book.synopsis || "A captivating story waiting to be discovered. Dive into this masterpiece and explore a world of imagination."}
          </p>
          
          <div className="hero-actions">
            <Link to={`/book/${book.id}`} className="hero-btn btn-primary">
              <Play size={18} fill="currentColor" /> Read Now
            </Link>
            <Link to={`/book/${book.id}`} className="hero-btn btn-secondary">
              <Info size={18} /> More Info
            </Link>
          </div>
        </div>
        
        <div className="hero-image-wrapper">
          <img 
            src={book.cover || placeholderImg} 
            alt={book.title} 
            onError={(e) => {
              (e.target as HTMLImageElement).src = placeholderImg;
            }}
          />
        </div>
      </div>
    </div>
  );
};

export default HeroSection;
