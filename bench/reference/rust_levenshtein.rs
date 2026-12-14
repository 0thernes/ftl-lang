// Reference Rust entry for the bddicken/languages Levenshtein benchmark.
// The distance function is the upstream generic (levenshtein/rust/src/levenshtein.rs
// at 48fce55eef1aab3d88cbc969ae0824d6fca31fcc) monomorphized to u32, which is the
// type their runner instantiates. Cargo release flags: opt-level 3, fat LTO,
// codegen-units 1, panic abort, overflow checks and debug assertions off.
// The distances wrapper matches calculate_distances in src/bin/run.rs.

use std::env;
use std::fs;
use std::time::Instant;

fn levenshtein_distance(s1: &str, s2: &str) -> u32 {
    assert!(s1.len().max(s2.len()) < (u32::MAX as usize) / 2);
    assert!(s1.is_ascii() && s2.is_ascii());

    let (s1, s2) = if s1.len() > s2.len() {
        (s2.as_bytes(), s1.as_bytes())
    } else {
        (s1.as_bytes(), s2.as_bytes())
    };

    let m = s1.len();
    let row_elements = m + 1;

    let mut prev_row: Vec<u32> = (0..row_elements).map(|i| i as u32).collect();
    let mut curr_row: Vec<u32> = vec![0; row_elements];

    for (j, ch2) in s2.iter().enumerate() {
        curr_row[0] = (j + 1) as u32;
        for (i, ch1) in s1.iter().enumerate() {
            let cost: u32 = if ch1 != ch2 { 1 } else { 0 };
            curr_row[i + 1] = (prev_row[i + 1] + 1)
                .min(curr_row[i] + 1)
                .min(prev_row[i] + cost);
        }
        std::mem::swap(&mut prev_row, &mut curr_row);
    }

    *prev_row.last().expect("last element")
}

fn calculate_distances(word_list: &[String]) -> Vec<u32> {
    let list_length = word_list.len();
    let mut results = Vec::with_capacity((list_length * (list_length - 1)) / 2);
    for (i, word_a) in word_list.iter().take(list_length - 1).enumerate() {
        let (_, cmp_words) = word_list.split_at(i + 1);
        for word_b in cmp_words.iter() {
            results.push(levenshtein_distance(word_a, word_b));
        }
    }
    results
}

fn read_lines(path: &str) -> Vec<String> {
    let text = fs::read_to_string(path).unwrap_or_else(|e| {
        eprintln!("could not read {path}: {e}");
        std::process::exit(1);
    });
    text.lines()
        .map(|l| l.trim_end_matches('\r'))
        .filter(|l| !l.is_empty())
        .map(|l| l.to_string())
        .collect()
}

fn main() {
    let args: Vec<String> = env::args().skip(1).collect();
    if args.len() != 3 {
        eprintln!("usage: rust-lev <run_ms> <warmup_ms> <words-file>");
        std::process::exit(2);
    }
    let run_ms: u128 = args[0].parse().unwrap();
    let warmup_ms: u128 = args[1].parse().unwrap();
    let words = read_lines(&args[2]);

    let warmup_budget = warmup_ms * 1_000_000;
    let mut total = 0u128;
    while total < warmup_budget {
        let t0 = Instant::now();
        let d = calculate_distances(&words);
        let dt = t0.elapsed().as_nanos();
        total += dt;
        std::hint::black_box(d.iter().fold(0u64, |a, n| a + *n as u64));
    }

    let budget = run_ms * 1_000_000;
    total = 0;
    let mut samples = Vec::new();
    let mut last = Vec::new();
    while total < budget {
        let t0 = Instant::now();
        let d = calculate_distances(&words);
        let dt = t0.elapsed().as_nanos();
        total += dt;
        samples.push(dt);
        last = d;
    }

    let n = samples.len();
    let mut sum = 0.0f64;
    let mut min = samples[0] as f64 / 1e6;
    let mut max = min;
    for dt in &samples {
        let ms = *dt as f64 / 1e6;
        sum += ms;
        if ms < min {
            min = ms;
        }
        if ms > max {
            max = ms;
        }
    }
    let mean = sum / n as f64;
    let mut ss = 0.0f64;
    for dt in &samples {
        let d = *dt as f64 / 1e6 - mean;
        ss += d * d;
    }
    let std = (ss / n as f64).sqrt();
    let checksum: u64 = last.iter().fold(0u64, |a, n| a + *n as u64);
    println!("{mean:.6},{std:.6},{min:.6},{max:.6},{n},{checksum}");
}
