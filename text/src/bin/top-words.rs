use std::io::{self, Read, Write};

fn main() -> io::Result<()> {
    let mut input = String::new();
    io::stdin().read_to_string(&mut input)?;
    let mut output = io::stdout().lock();
    for (word, count) in text::top_words(&input, 5) {
        writeln!(output, "{count}\t{word}")?;
    }
    output.flush()
}
