namespace Shared;

public class Input
{
    public static IEnumerable<string> ReadLines()
    {
        var path = Path.Combine(AppContext.BaseDirectory, "input.txt");
        return File.ReadLines(path);
    }

    public static IAsyncEnumerable<string> ReadLinesAsync()
    {
        var path = Path.Combine(AppContext.BaseDirectory, "input.txt");
        return File.ReadLinesAsync(path);
    }
}
