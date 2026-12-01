using System.Reflection;
using Shared;

namespace Benchmark;

/// <summary>A discovered <see cref="ISolution"/> implementation.</summary>
public sealed record SolutionInfo(string Name, Type Type)
{
    /// <summary>The project (assembly) the solution lives in, e.g. "Day1".</summary>
    public string Project => Type.Assembly.GetName().Name!;

    /// <summary>Folder holding this solution's input.txt in the benchmark output.</summary>
    public string InputDirectory => Path.Combine(AppContext.BaseDirectory, "inputs", Project);

    public Func<Task<string>> Part1 => Bind(nameof(ISolution.Part1));
    public Func<Task<string>> Part2 => Bind(nameof(ISolution.Part2));

    private Func<Task<string>> Bind(string method) =>
        Type.GetMethod(method, BindingFlags.Public | BindingFlags.Static, Type.EmptyTypes)!
            .CreateDelegate<Func<Task<string>>>();
}

/// <summary>Finds every ISolution class in the Day* assemblies next to this executable.</summary>
public static class SolutionCatalog
{
    private static readonly Lazy<IReadOnlyList<SolutionInfo>> _all = new(Discover);

    public static IReadOnlyList<SolutionInfo> All => _all.Value;

    public static SolutionInfo Get(string name) =>
        All.FirstOrDefault(s => s.Name.Equals(name, StringComparison.OrdinalIgnoreCase))
        ?? throw new ArgumentException($"Unknown solution '{name}'.");

    private static IReadOnlyList<SolutionInfo> Discover()
    {
        var solutionInterface = typeof(ISolution);

        return Directory.EnumerateFiles(AppContext.BaseDirectory, "Day*.dll")
            .Select(path => Assembly.Load(AssemblyName.GetAssemblyName(path)))
            .SelectMany(SafeGetTypes)
            .Where(t => t is { IsClass: true, IsAbstract: false } && t.GetInterfaces().Contains(solutionInterface))
            .Select(t => new SolutionInfo(t.FullName!, t))
            .OrderBy(s => DayNumber(s.Project))
            .ThenBy(s => s.Name.Length) // "Day1" before "Day1Opt"
            .ThenBy(s => s.Name, StringComparer.OrdinalIgnoreCase)
            .ToList();
    }

    private static IEnumerable<Type> SafeGetTypes(Assembly assembly)
    {
        try { return assembly.GetTypes(); }
        catch (ReflectionTypeLoadException e) { return e.Types.OfType<Type>(); }
    }

    private static int DayNumber(string project) =>
        int.TryParse(new string(project.Where(char.IsDigit).ToArray()), out var n) ? n : int.MaxValue;
}
