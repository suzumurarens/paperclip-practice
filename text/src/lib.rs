//! A tiny practice library.

/// Counts the words in a text. Words are separated by white space.
pub fn count_words(text: &str) -> usize {
    text.split_whitespace().count()
}

/// Counts the lines in a text using the standard string line iterator.
pub fn count_lines(text: &str) -> usize {
    text.lines().count()
}

#[cfg(test)]
mod tests {
    use super::{count_lines, count_words};

    #[test]
    fn counts_words() {
        assert_eq!(count_words(""), 0);
        assert_eq!(count_words("one two  three\n"), 3);
    }

    #[test]
    fn counts_lines() {
        assert_eq!(count_lines(""), 0);
        assert_eq!(count_lines("a"), 1);
        assert_eq!(count_lines("a\nb"), 2);
        assert_eq!(count_lines("a\n"), 1);
        assert_eq!(count_lines("a\n\nb"), 3);
    }
}
