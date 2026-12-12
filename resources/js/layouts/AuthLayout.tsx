import { defineComponent } from "vue";

export default defineComponent({
  name: "AuthLayout",
  props: { title: { type: String, default: "" }, subtitle: { type: String, default: "" } },
  setup(props, { slots }) {
    return () => (
      <main id="main-content" class="bg-default text-default flex min-h-dvh items-center justify-center px-5 py-8">
        <section class="w-full max-w-md">
          <header class="mb-6 text-center">
            <span class="bg-primary text-inverted mb-4 inline-grid size-11 place-items-center rounded-xl text-sm font-bold">
              B
            </span>
            {props.title ? <h1 class="text-highlighted text-2xl font-semibold tracking-tight">{props.title}</h1> : null}
            {props.subtitle ? <p class="text-muted mt-1.5 text-sm">{props.subtitle}</p> : null}
          </header>
          {slots.default?.()}
        </section>
      </main>
    );
  },
});
