// Renders one review. The `vulnerable` prop is the Stored XSS (#2) switch:
//
// VULNERABLE: we hand the raw review title/body to dangerouslySetInnerHTML,
// so any HTML/script in it is parsed and executed by every visitor's browser.
//
// FIXED (TODO, you implement this): render title/body as plain JSX text
// instead -- just `{review.title}` / `{review.body}` -- which React escapes
// automatically. That's the whole fix for #2: stop using
// dangerouslySetInnerHTML for user-authored text.
export default function ReviewItem({ review, vulnerable }) {
  return (
    <div className="card">
      <p className="stars">{'★'.repeat(review.rating)}{'☆'.repeat(5 - review.rating)}</p>
      {vulnerable ? (
        <>
          <h4 dangerouslySetInnerHTML={{ __html: review.title }} />
          <div dangerouslySetInnerHTML={{ __html: review.body }} />
        </>
      ) : (
        // TODO(you): this is the fixed branch for Stored XSS (#2).
        // Currently it just falls back to the same unsafe render so the app
        // keeps working end-to-end -- replace the two lines below with
        // plain JSX text ({review.title} / {review.body}).
        <>
          <h4 dangerouslySetInnerHTML={{ __html: review.title }} />
          <div dangerouslySetInnerHTML={{ __html: review.body }} />
        </>
      )}
      <p className="muted">by {review.authorName}</p>
    </div>
  )
}
