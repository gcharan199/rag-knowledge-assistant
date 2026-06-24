// A tiny demo corpus + suggested questions so a first-time visitor can see the
// grounding AND the abstention behaviour in a few clicks, without having to
// supply their own documents. The "out of corpus" suggestions deliberately have
// no supporting passage, demonstrating the honest "I don't know" guardrail.

export interface DemoDoc {
  title: string;
  text: string;
}

export const demoDocs: DemoDoc[] = [
  {
    title: "Mars Facts",
    text: `Mars is the fourth planet from the Sun and the second-smallest planet in the Solar System. It is often called the "Red Planet" because iron oxide (rust) on its surface gives it a reddish appearance.

Mars has two small moons, Phobos and Deimos, which are thought to be captured asteroids. A day on Mars, called a sol, is slightly longer than an Earth day at about 24 hours and 39 minutes.

The largest volcano in the Solar System, Olympus Mons, is on Mars. It stands about 22 kilometers tall, nearly three times the height of Mount Everest.`,
  },
  {
    title: "Espresso Basics",
    text: `Espresso is a concentrated coffee beverage brewed by forcing hot water under high pressure through finely-ground coffee beans. A standard single shot uses about 7 to 9 grams of coffee and yields roughly 30 milliliters of liquid.

The pressure used in espresso extraction is typically around 9 bars. This pressure is what produces the characteristic layer of foam on top, known as crema.

Robusta beans contain roughly twice as much caffeine as Arabica beans, which is why some espresso blends include Robusta for an extra kick and a thicker crema.`,
  },
];

export const demoSuggestions: string[] = [
  // In-corpus — should produce a grounded, cited answer.
  "Why is Mars called the Red Planet?",
  "How much pressure does espresso brewing use?",
  // Out-of-corpus — should abstain.
  "What is the capital of France?",
];
