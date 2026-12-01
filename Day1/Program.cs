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
