use std::io::Write;
use std::process::{Command, Output, Stdio};
use text::top_words;

#[test]
fn frequency_and_order() {
    let cases: &[(_, _, &[(&str, usize)])] = &[
        ("One two one", 5, &[("one", 2), ("two", 1)]),
        ("z b a b z", 5, &[("z", 2), ("b", 2), ("a", 1)]),
        ("É é Ａ ａ", 5, &[("é", 2), ("ａ", 2)]),
        ("a!\u{2003}a\na!", 5, &[("a!", 2), ("a", 1)]),
        ("\t \n", 5, &[]),
        (
            "f e d c b a",
            5,
            &[("f", 1), ("e", 1), ("d", 1), ("c", 1), ("b", 1)],
        ),
        ("a", 0, &[]),
    ];
    for &(input, limit, expected) in cases {
        let counts = top_words(input, limit);
        let actual: Vec<_> = counts
            .iter()
            .map(|(word, count)| (word.as_str(), *count))
            .collect();
        assert_eq!(actual, expected, "{input:?}");
    }
}

fn run(input: &[u8]) -> Output {
    let mut child = Command::new(env!("CARGO_BIN_EXE_top-words"))
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn()
        .unwrap();
    child.stdin.take().unwrap().write_all(input).unwrap();
    child.wait_with_output().unwrap()
}

#[test]
fn command_io() {
    let output = run(b"A\0 a\0 \" \\");
    assert!(output.status.success());
    assert_eq!(output.stdout, b"2\ta\0\n1\t\"\n1\t\\\n");
    let empty = run(b"");
    assert!(empty.status.success());
    assert!(empty.stdout.is_empty());
    assert!(!run(b"\xff").status.success());
}

#[test]
fn command_limits_output_to_five_rows() {
    let output = run(b"f e d c b a");
    assert!(output.status.success());
    assert_eq!(output.stdout, b"1\tf\n1\te\n1\td\n1\tc\n1\tb\n");
}
