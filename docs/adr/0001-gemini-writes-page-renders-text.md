# Gemini writes the words, the page renders them

Gemini invents every word on the Poster: the Band name, the Album title, and the Tracklist with track lengths. Gemini's image model generates only pictures, the Album Cover and the Band Photo, and never paints text into them. The page sets all text as real type over the images.

We decided this because image models still misspell long text, and a Tracklist has to be sharp and exactly right.

## Considered Options

- **Image model paints all text into the Poster.** It looks rawer, but it often garbles song titles and lengths. Rejected.
