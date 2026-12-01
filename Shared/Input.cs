using System.Text;

namespace Shared;

public class Input
{
    private static string _directory = AppContext.BaseDirectory;
    private static byte[]? _bytes;
    private static string? _text;

    /// <summary>
    /// Directory containing input.txt. Defaults to the running app's output directory;
    /// the benchmark runner points it at the selected day's input folder.
    /// Changing it discards any preloaded input.
    /// </summary>
    public static string Directory
    {
        get => _directory;
        set { _directory = value; ClearPreload(); }
    }

    private static string FilePath => Path.Combine(Directory, "input.txt");

    /// <summary>
    /// Reads input.txt into memory once so later reads skip disk I/O and decoding.
    /// Used by the benchmark to measure the algorithm (including parsing) without file access.
    /// </summary>
    public static void Preload()
    {
        _bytes = File.ReadAllBytes(FilePath);
        _text = Encoding.UTF8.GetString(_bytes);
    }

    public static void ClearPreload() => (_bytes, _text) = (null, null);

    public static IEnumerable<string> ReadLines() =>
        _text is null ? File.ReadLines(FilePath) : SplitLines(_text);

    public static IAsyncEnumerable<string> ReadLinesAsync() =>
        _text is null ? File.ReadLinesAsync(FilePath) : SplitLines(_text).ToAsyncEnumerable();

    /// <summary>Raw file bytes. When preloaded this is a shared buffer — do not modify it.</summary>
    public static byte[] ReadAllBytes() => _bytes ?? File.ReadAllBytes(FilePath);

    private static IEnumerable<string> SplitLines(string text)
    {
        using var reader = new StringReader(text);
        while (reader.ReadLine() is { } line) yield return line;
    }
}
