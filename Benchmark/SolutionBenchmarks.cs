using BenchmarkDotNet.Attributes;
using BenchmarkDotNet.Configs;
using Shared;

namespace Benchmark;

[MemoryDiagnoser]
[GroupBenchmarksBy(BenchmarkLogicalGroupRule.ByCategory)]
public class SolutionBenchmarks
{
    /// <summary>Populated by Program before BenchmarkDotNet runs; the values are baked into the generated benchmark process.</summary>
    public static IReadOnlyList<string> Selected { get; set; } = [];

    public static IEnumerable<string> SelectedSolutions => Selected;

    /// <summary>
    /// "Memory": input preloaded in GlobalSetup, so only the algorithm (incl. parsing) is timed.
    /// "Disk": input.txt is read from disk on every call.
    /// </summary>
    public static string Mode { get; set; } = "Memory";

    public static IEnumerable<string> Modes => [Mode];

    [ParamsSource(nameof(SelectedSolutions))]
    public string Solution { get; set; } = "";

    [ParamsSource(nameof(Modes))]
    public string Source { get; set; } = "Memory";

    private Func<Task<string>> _part1 = null!;
    private Func<Task<string>> _part2 = null!;

    [GlobalSetup]
    public void Setup()
    {
        var info = SolutionCatalog.Get(Solution);
        Input.Directory = info.InputDirectory;
        if (Source == "Memory") Input.Preload();
        _part1 = info.Part1;
        _part2 = info.Part2;
    }

    [Benchmark, BenchmarkCategory("Part1")]
    public Task<string> Part1() => _part1();

    [Benchmark, BenchmarkCategory("Part2")]
    public Task<string> Part2() => _part2();
}
