using BenchmarkDotNet.Configs;
using BenchmarkDotNet.Filters;
using BenchmarkDotNet.Jobs;
using BenchmarkDotNet.Running;
using Benchmark;
using Shared;

// Usage:
//   dotnet run -c Release --project Benchmark                       interactive picker
//   dotnet run -c Release --project Benchmark -- Day1 Day1Opt       compare specific classes
//   dotnet run -c Release --project Benchmark -- "Day1*"            wildcard match
//   options: --part 1|2   only benchmark one part
//            --quick      fewer iterations (less accurate, much faster)
//            --with-io    include reading input.txt from disk in the timing
//                         (default: input is preloaded, so only the algorithm + parsing is timed)
//            --check      verify answers only, skip benchmarking
//            --list       list discovered solutions

var patterns = new List<string>();
int? part = null;
bool quick = false, checkOnly = false, listOnly = false, withIo = false;

for (int i = 0; i < args.Length; i++)
{
    switch (args[i].ToLowerInvariant())
    {
        case "--part" when i + 1 < args.Length && args[i + 1] is "1" or "2":
            part = int.Parse(args[++i]);
            break;
        case "--quick": quick = true; break;
        case "--check": checkOnly = true; break;
        case "--with-io": withIo = true; break;
        case "--list": listOnly = true; break;
        case var a when a.StartsWith("--"):
            Console.Error.WriteLine($"Unknown option '{args[i]}'.");
            return 1;
        default: patterns.Add(args[i]); break;
    }
}

var all = SolutionCatalog.All;
if (all.Count == 0)
{
    Console.Error.WriteLine("No ISolution classes found in any Day* project.");
    return 1;
}

if (listOnly)
{
    foreach (var s in all) Console.WriteLine($"{s.Name,-20} ({s.Project})");
    return 0;
}

var selected = patterns.Count > 0 ? Match(patterns) : Pick();
if (selected is null) return 1;
if (selected.Count == 0)
{
    Console.Error.WriteLine("No solutions selected.");
    return 1;
}

if (!await CheckAnswers(selected) && !checkOnly)
{
    Console.Write("Answers differ between solutions. Benchmark anyway? [y/N] ");
    if (!(Console.ReadLine()?.Trim().StartsWith('y') ?? false)) return 1;
}
if (checkOnly) return 0;

SolutionBenchmarks.Selected = selected.Select(s => s.Name).ToList();
SolutionBenchmarks.Mode = withIo ? "Disk" : "Memory";

var config = DefaultConfig.Instance.WithOptions(ConfigOptions.JoinSummary);
if (quick) config = config.AddJob(Job.ShortRun);
if (part is not null) config = config.AddFilter(new AnyCategoriesFilter([$"Part{part}"]));

BenchmarkRunner.Run<SolutionBenchmarks>(config);
return 0;

// ---------------------------------------------------------------------------

List<SolutionInfo>? Match(List<string> pats)
{
    var result = new List<SolutionInfo>();
    foreach (var p in pats)
    {
        var hits = all.Where(s => Glob(p, s.Name)).ToList();
        if (hits.Count == 0)
        {
            Console.Error.WriteLine($"No solution matches '{p}'. Available: {string.Join(", ", all.Select(s => s.Name))}");
            return null;
        }
        result.AddRange(hits.Except(result));
    }
    return result;
}

static bool Glob(string pattern, string name) =>
    System.Text.RegularExpressions.Regex.IsMatch(name,
        "^" + System.Text.RegularExpressions.Regex.Escape(pattern).Replace(@"\*", ".*").Replace(@"\?", ".") + "$",
        System.Text.RegularExpressions.RegexOptions.IgnoreCase);

List<SolutionInfo>? Pick()
{
    Console.WriteLine("Available solutions:");
    for (int i = 0; i < all.Count; i++)
        Console.WriteLine($"  [{i + 1}] {all[i].Name}");
    Console.Write("Select solutions to compare (e.g. \"1 2\", \"1-3\", or names; blank = all): ");

    var line = Console.ReadLine()?.Trim() ?? "";
    if (line.Length == 0) return all.ToList();

    var result = new List<SolutionInfo>();
    foreach (var token in line.Split([' ', ','], StringSplitOptions.RemoveEmptyEntries))
    {
        var range = token.Split('-');
        if (range.Length == 2 && int.TryParse(range[0], out var lo) && int.TryParse(range[1], out var hi)
            && lo >= 1 && hi <= all.Count && lo <= hi)
        {
            result.AddRange(all.Skip(lo - 1).Take(hi - lo + 1).Except(result));
        }
        else if (int.TryParse(token, out var n) && n >= 1 && n <= all.Count)
        {
            if (!result.Contains(all[n - 1])) result.Add(all[n - 1]);
        }
        else
        {
            var matched = Match([token]);
            if (matched is null) return null;
            result.AddRange(matched.Except(result));
        }
    }
    return result;
}

// Runs each selected solution once and prints its answers, so you can confirm an
// optimized version still gets the right result before timing it.
// Returns false if solutions for the same day disagree.
async Task<bool> CheckAnswers(List<SolutionInfo> solutions)
{
    var rows = new List<(SolutionInfo Info, string P1, string P2)>();
    foreach (var s in solutions)
    {
        Input.Directory = s.InputDirectory;
        if (!withIo) Input.Preload(); // check answers via the same path the benchmark will use
        rows.Add((s, await Run(s.Part1), await Run(s.Part2)));
    }
    Input.Directory = AppContext.BaseDirectory;

    int w = Math.Max(8, rows.Max(r => r.Info.Name.Length));
    int w1 = Math.Max(5, rows.Max(r => r.P1.Length));
    Console.WriteLine();
    Console.WriteLine($"{"Solution".PadRight(w)}  {"Part1".PadRight(w1)}  Part2");
    Console.WriteLine($"{new string('-', w)}  {new string('-', w1)}  {new string('-', 5)}");

    bool ok = true;
    foreach (var group in rows.GroupBy(r => r.Info.Project))
    {
        bool p1Agree = group.Select(r => r.P1).Distinct().Count() == 1;
        bool p2Agree = group.Select(r => r.P2).Distinct().Count() == 1;
        ok &= p1Agree && p2Agree;

        foreach (var r in group)
            Console.WriteLine($"{r.Info.Name.PadRight(w)}  {(r.P1 + (p1Agree ? "" : " ≠")).PadRight(w1)}  {r.P2}{(p2Agree ? "" : " ≠")}");
    }
    Console.WriteLine();
    return ok;
}

static async Task<string> Run(Func<Task<string>> f)
{
    try { return await f(); }
    catch (Exception e) { return $"<{e.GetType().Name}: {e.Message}>"; }
}
