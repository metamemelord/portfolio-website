export async function loadPageData(route, apiOrigin, currentProfile, currentPage = {}) {
  async function get(path) {
    try {
      const response = await fetch(apiOrigin + "/api/" + path, {
        cache: "no-store",
        signal: AbortSignal.timeout(3500)
      });
      if (response.ok) return await response.json();
    } catch {
      // The route can render its normal empty state if an API is unavailable.
    }
    return undefined;
  }

  const profileRequest = currentProfile?.name ? currentProfile : get("profile");
  const page = { ...currentPage };
  const sources = ["socials", "experiences", "technologies", "repos"];
  if (route.name === "home") {
    const [socials, experiences, technologies, repos] = await Promise.all(
      sources.map(source => source in page ? undefined : get(source))
    );
    // Mongo-backed endpoints may return null for an empty collection.
    // The repository endpoint returns null while its first refresh is pending.
    if (Array.isArray(socials) || socials === null) page.socials = (socials ?? [])
      .filter(social => social?.display === true &&
        typeof social.url === "string" && /^(https?:\/\/|mailto:|tel:|\/)/i.test(social.url))
      .map(({ id, name, handle, url, media_type, src, css_class }) => ({
        id, name, handle, url, media_type, src, css_class
      }));
    if (Array.isArray(experiences) || experiences === null) page.experiences = (experiences ?? []).map(({ _id, company, title, from_date, to_date, responsibilities }) => ({
      _id, company, title, from_date, to_date, responsibilities
    }));
    if (Array.isArray(technologies) || technologies === null) page.technologies = (technologies ?? [])
      .filter(technology => technology?.display === true)
      .map(({ name, url, media_type, src, css_class }) => ({
        name, url, media_type, src, css_class
      }));
    if (Array.isArray(repos)) page.repos = repos.map(({ name, description, language, pushed_at, html_url, homepage, fork_url }) => ({
      name, description, language, pushed_at, html_url, homepage, fork_url
    }));
  }

  const profile = await profileRequest;
  return {
    profile: profile ?? currentProfile ?? null,
    page,
    complete: Boolean(profile?.name) && (route.name !== "home" || sources.every(source => source in page))
  };
}
