import React, { useEffect, useState } from 'react';
import { getBooks } from '../services/api';
import type { Book } from '../types';
import HeroSection from '../components/HeroSection';
import BookRow from '../components/BookRow';
import LoadingSpinner from '../components/LoadingSpinner';
import ErrorMessage from '../components/ErrorMessage';
import '../styles/Home.css';

const Home: React.FC = () => {
  const [heroBook, setHeroBook] = useState<Book | null>(null);
  const [trendingBooks, setTrendingBooks] = useState<Book[]>([]);
  const [newReleases, setNewReleases] = useState<Book[]>([]);
  const [classics, setClassics] = useState<Book[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        // Fetch different "pages" to simulate categories
        const [page1, page2, page3] = await Promise.all([
          getBooks(1, 10),
          getBooks(2, 10),
          getBooks(3, 10)
        ]);

        if (page1.data.length > 0) {
          setHeroBook(page1.data[0]);
          setTrendingBooks(page1.data.slice(1)); // Rest of page 1
        }
        
        setNewReleases(page2.data);
        setClassics(page3.data);
        
      } catch (err) {
        setError('Failed to load library collection.');
        console.error(err);
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, []);

  if (loading) return <LoadingSpinner />;
  if (error) return <ErrorMessage message={error} />;

  return (
    <div className="home-page-netflix">
      {heroBook && <HeroSection book={heroBook} />}
      
      <div className="rows-container">
        <BookRow title="Trending Now" books={trendingBooks} />
        <BookRow title="New Releases" books={newReleases} />
        <BookRow title="Timeless Classics" books={classics} />
      </div>
    </div>
  );
};

export default Home;
