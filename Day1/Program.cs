using Shared;

string part1 = await Day1.Part1();

Console.WriteLine(part1);

string part2 = await Day1.Part2();

Console.WriteLine(part2);

class Day1 : ISolution
{
    public static async Task<string> Part1()
    {
        var counts = await Input.ReadLinesAsync().AggregateAsync(new Dictionary<int, int>(), (counts, line) =>
        {
            int key = int.Parse(line);

            var current = counts.GetValueOrDefault(key, 0);

            counts[key] = current + 1;

            return counts;
        });

        // Get top 3
        var top = counts.OrderByDescending(k => k.Value).Take(3);

        // Multiply together
        var sln = top.Aggregate(1, (agg, next) => agg * next.Key);

        return sln.ToString();
    }

    public static async Task<string> Part2()
    {
        var counts = await Input.ReadLinesAsync().AggregateAsync(new Dictionary<int, int>(), (counts, line) =>
        {
            int key = int.Parse(line);

            var current = counts.GetValueOrDefault(key, 0);

            counts[key] = current + 1;

            return counts;
        });

        // Get bottom 3
        var top = counts.OrderBy(k => k.Value).Take(3);

        // Multiply together
        var sln = top.Aggregate(1, (agg, next) => agg * next.Key);

        return sln.ToString();
    }
}

/// <summary>
/// Allocation-light version of <see cref="Day1"/>:
/// - reads the raw bytes once and parses integers by hand (no strings, no int.Parse)
/// - counts into an array indexed by value instead of a Dictionary
/// - picks the top/bottom 3 in a single pass instead of sorting
/// Ties are broken by first appearance, matching Day1's stable OrderBy over Dictionary insertion order.
/// Assumes non-negative values (the counts array grows as needed).
/// </summary>
class Day1Opt : ISolution
{
    public static Task<string> Part1() => Task.FromResult(Solve(mostFrequent: true).ToString());

    public static Task<string> Part2() => Task.FromResult(Solve(mostFrequent: false).ToString());

    private static int Solve(bool mostFrequent)
    {
        ReadOnlySpan<byte> data = Input.ReadAllBytes();

        var counts = new int[1024];
        var order = new int[1024]; // distinct values in first-seen order
        int distinct = 0;

        int value = 0;
        bool inNumber = false;
        foreach (byte b in data)
        {
            uint digit = (uint)(b - '0');
            if (digit <= 9)
            {
                value = value * 10 + (int)digit;
                inNumber = true;
            }
            else if (inNumber)
            {
                Add(value);
                value = 0;
                inNumber = false;
            }
        }
        if (inNumber) Add(value);

        // Single-pass top-3 selection; strict comparisons keep earlier values ahead on ties.
        Span<int> keys = stackalloc int[3];
        Span<int> best = stackalloc int[3];
        int filled = 0;

        for (int i = 0; i < distinct; i++)
        {
            int v = order[i];
            int c = counts[v];

            int pos = filled;
            while (pos > 0 && (mostFrequent ? c > best[pos - 1] : c < best[pos - 1])) pos--;
            if (pos >= 3) continue;

            for (int j = Math.Min(filled, 2); j > pos; j--)
            {
                best[j] = best[j - 1];
                keys[j] = keys[j - 1];
            }
            best[pos] = c;
            keys[pos] = v;
            if (filled < 3) filled++;
        }

        int product = 1;
        for (int i = 0; i < filled; i++) product *= keys[i];
        return product;

        void Add(int v)
        {
            if (v >= counts.Length) Array.Resize(ref counts, Math.Max(v + 1, counts.Length * 2));
            if (counts[v]++ == 0)
            {
                if (distinct == order.Length) Array.Resize(ref order, order.Length * 2);
                order[distinct++] = v;
            }
        }
    }
}
