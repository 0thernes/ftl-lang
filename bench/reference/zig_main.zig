// Times the upstream Zig distance function (levenshtein.zig from
// bddicken/languages @ 48fce55) the way run.zig does: one ArenaAllocator
// for the whole process, two heap rows per call, u32 costs, ReleaseFast.
const std = @import("std");
const levenshteinDistance = @import("levenshtein.zig").levenshteinDistance;

fn calculateDistances(allocator: std.mem.Allocator, words: []const []const u8) ![]u32 {
    const lev = levenshteinDistance(u32);
    const n = words.len;
    const count = n * (n - 1) / 2;
    var results = try std.ArrayList(u32).initCapacity(allocator, count);
    var i: usize = 0;
    while (i + 1 < n) : (i += 1) {
        const word_a = words[i];
        for (words[i + 1 ..]) |word_b| {
            const distance = lev(allocator, &word_a, &word_b);
            try results.append(distance);
        }
    }
    return results.items;
}

fn readLines(allocator: std.mem.Allocator, path: []const u8) ![][]const u8 {
    const file = try std.fs.cwd().openFile(path, .{});
    defer file.close();
    const text = try file.readToEndAlloc(allocator, 64 * 1024 * 1024);
    var list = std.ArrayList([]const u8).init(allocator);
    var it = std.mem.splitScalar(u8, text, '\n');
    while (it.next()) |line| {
        var trimmed = line;
        if (trimmed.len > 0 and trimmed[trimmed.len - 1] == '\r') trimmed = trimmed[0 .. trimmed.len - 1];
        if (trimmed.len == 0) continue;
        try list.append(trimmed);
    }
    return list.items;
}

fn meanStats(samples: []const u64, checksum: u64) !void {
    var sum: f64 = 0;
    var min: f64 = @as(f64, @floatFromInt(samples[0])) / 1e6;
    var max: f64 = min;
    for (samples) |dt| {
        const ms = @as(f64, @floatFromInt(dt)) / 1e6;
        sum += ms;
        if (ms < min) min = ms;
        if (ms > max) max = ms;
    }
    const mean = sum / @as(f64, @floatFromInt(samples.len));
    var ss: f64 = 0;
    for (samples) |dt| {
        const d = @as(f64, @floatFromInt(dt)) / 1e6 - mean;
        ss += d * d;
    }
    const stddev = @sqrt(ss / @as(f64, @floatFromInt(samples.len)));
    const stdout = std.io.getStdOut().writer();
    try stdout.print("{d:.6},{d:.6},{d:.6},{d:.6},{d},{d}\n", .{ mean, stddev, min, max, samples.len, checksum });
}

pub fn main() !void {
    var arena = std.heap.ArenaAllocator.init(std.heap.page_allocator);
    defer arena.deinit();
    const allocator = arena.allocator();

    const args = try std.process.argsAlloc(allocator);
    if (args.len != 4) {
        std.debug.print("usage: zig-lev <run_ms> <warmup_ms> <words-file>\n", .{});
        std.process.exit(2);
    }
    const run_ms = try std.fmt.parseInt(u64, args[1], 10);
    const warmup_ms = try std.fmt.parseInt(u64, args[2], 10);
    const words = try readLines(allocator, args[3]);

    var timer = try std.time.Timer.start();
    var total: u64 = 0;
    const warmup_budget = warmup_ms * 1_000_000;
    while (total < warmup_budget) {
        timer.reset();
        const d = try calculateDistances(allocator, words);
        const dt = timer.read();
        total += dt;
        var sink: u64 = 0;
        for (d) |x| sink += x;
        std.mem.doNotOptimizeAway(sink);
    }

    total = 0;
    var samples = std.ArrayList(u64).init(allocator);
    var last: []u32 = &.{};
    const budget = run_ms * 1_000_000;
    while (total < budget) {
        timer.reset();
        last = try calculateDistances(allocator, words);
        const dt = timer.read();
        total += dt;
        try samples.append(dt);
    }
    var checksum: u64 = 0;
    for (last) |x| checksum += x;
    try meanStats(samples.items, checksum);
}
