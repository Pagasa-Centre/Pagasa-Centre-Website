import type { Ministry } from "@/types";

export const ministries: Ministry[] = [
  {
    id: "sunday-celebration",
    name: "Sunday Cell Celebration",
    day: "Sunday",
    time: "2:00 PM",
    description:
      "Join us every Sunday at 2PM for the uplifting Pag-Asa Centre Celebration!",
    imageUrl: "/ministry-sunday.jpg",
    location: "Jo Richardson Community School",
    leaders: [{ name: "Dr. Godofredo Ambat" }],
    aboutSections: [
      {
        body: [
          "Every Sunday at 2 PM, we gather as a community at Pag-Asa Centre to celebrate the goodness of God and the beauty of fellowship. Our Sunday 'Cell' Celebration is a time of worship, reflection, and spiritual growth.",
          "Experience the uplifting power of prayer, music and inspiring messages that resonate with your heart and soul. Whether you're seeking spiritual guidance, connecting with fellow believers or simply looking to find hope and inspiration, our Sunday Celebration is the perfect place to be.",
          "Come as you are and feel the warmth of our community. At Pag-Asa Centre, we believe in the transformative power of faith and unity. Join us at 2 PM every Sunday to be part of a joyful, faith-filled experience that will enrich your life and deepen your connection with God.",
          "We look forward to sharing this sacred time with you!",
        ],
      },
    ],
  },
  {
    id: "wildsons",
    getInvolvedHref: "/ministry/wildsons/get-involved",
    name: "Wildsons",
    day: "Friday",
    time: "6:30 PM",
    description:
      "To all youth, join us every Friday at 6:30 PM for Wildsons — a space built for the next generation.",
    imageUrl: "/ministry-wildsons.jpg",
    leaders: [{ name: "Gosh Ambat" }],
  },
  {
    id: "production-team",
    getInvolvedHref: "/ministry/production-team/get-involved",
    name: "Production Team",
    day: "Sunday",
    time: "2:00 PM",
    description:
      "The Production ministry is responsible for transporting, assembling, and storing the church's assets and equipment. This ministry involves some lifting and coordination however it is so rewarding to see that all the equipment are working and in its right place.",
    imageUrl: "/ministry-production.jpg",
    location: "Jo Richardson Community School",
    leaders: [{ name: "Kenneth Camposano" }],
    aboutSections: [
      {
        body: [
          "Our church has a dedicated Production Team that is responsible for creating an atmosphere of worship and celebration through decorations and visual effects. The team is comprised of talented volunteers and designers who are passionate about using their gifts to enhance the worship experience. They also help provide decorations and visual effects for special events throughout the year. They are an integral part of our church's ministry, helping to create a sense of joy and celebration in everything that we do.",
          "If you are interested in joining our Production Team or would like more information, please don't hesitate to contact your cell leader or click \"Get Involved\" below. We would love to have you join our team and help us create beautiful and inspiring worship experiences for our congregation.",
        ],
      },
    ],
  },
  {
    id: "childrens-ministry",
    getInvolvedHref: "/ministry/childrens-ministry/get-involved",
    name: "Children's Ministry",
    day: "Sunday",
    time: "3:00 PM",
    description:
      "Our Children's Ministry is dedicated to nurturing their spiritual growth and helping them discover the love of Jesus Christ.",
    imageUrl: "/ministry-children.jpg",
    location: "Jo Richardson Community School",
    leaders: [{ name: "Regina Bulaong" }],
    aboutSections: [
      {
        body: [
          "At Pag-Asa Centre, we believe that children are a precious gift from God, and our Children's Ministry is dedicated to nurturing their spiritual growth and helping them discover the love of Jesus Christ. We are inspired by Jesus' own words when He emphasized the importance of children in the Kingdom of God, declaring, \"Let the little children come to me, and do not hinder them, for the kingdom of heaven belongs to such as these\" (Matthew 19:14, NIV).",
        ],
      },
      {
        heading: "Passionate Volunteers, Dedicated to Your Children's Faith",
        body: [
          "Our Children's Ministry, led by a team of dedicated and passionate volunteers, is committed to creating a safe, loving, and engaging environment where children can learn, grow, and develop a strong foundation of faith. Our volunteers are enthusiastic about guiding your little ones in their journey to know, love, and follow Jesus.",
        ],
      },
      {
        heading: "Join Our Ministry Family",
        body: [
          "If you share our passion for nurturing the spiritual growth of children and helping them build a lasting relationship with God, we invite you to become a part of our Children's Ministry team. Your unique talents and gifts can make a meaningful difference in the lives of our young ones.",
        ],
      },
      {
        heading: "Raising the Next Godly Generation, Together",
        body: [
          "We firmly believe that by investing in our children today, we are shaping the future of our church and community. Together, as a faith community, we can play a vital role in raising the next godly generation. Our mission is to equip children with the knowledge, values, and faith that will guide them throughout their lives.",
        ],
      },
      {
        heading: "Join Us Today",
        body: [
          "Whether you're a parent looking to involve your child in our ministry or an individual with a heart to serve the Lord through the Children's Ministry, we welcome you with open arms. Come and join us as we embark on this inspiring journey of faith, hope, and love with the youngest members of our church family.",
          "Together, we can make a lasting impact in the lives of our children and help them shine as lights in the world, sharing God's love and grace with everyone they meet.",
          "Join our Children's Ministry by clicking the \"Get involved\" button and filling in the form.",
        ],
      },
    ],
  },
  {
    id: "media-ministry",
    getInvolvedHref: "/ministry/media-ministry/get-involved",
    name: "Media Ministry",
    day: "Sunday",
    time: "2:00 PM",
    description:
      "The Media Ministry is the Church's evangelistic extension that focuses on using media to spread the word of God.",
    imageUrl: "/ministry-media.jpg",
    location: "Jo Richardson Community School",
    leaders: [{ name: "Diane Nadurata" }],
    aboutSections: [
      {
        body: [
          "The Media Ministry is the Church's evangelistic extension that focuses on using media to spread the word of God. The technical assistance needed for our worship services, archived teachings, sermon messages, and other events will be taught. You will have the chance to use various forms of technology, media outlets, and social media platforms to effectively share the Good News of Jesus Christ with people all over the world if you choose to serve in the team!",
          "You have lots of options for serving in the media ministry. The Pag-Asa Centre Media team is here to assist you in learning what you'll need to know while having fun!",
        ],
      },
      {
        heading: "How to get involved in the ministry?",
        body: [
          "Please contact Diane Nadurata or your cell leader if you want to be a member. You can also click \"Get Involved\" below and fill in the form!",
        ],
      },
      {
        heading: "Ministry activities and schedule",
        body: ["Media Ministry serves every Sunday from 2pm-5pm. Activities involve:"],
        bullets: ["Photography", "Videography", "Editing", "Projection"],
      },
    ],
  },
  {
    id: "creative-arts",
    getInvolvedHref: "/ministry/creative-arts/get-involved",
    name: "Creative Arts",
    day: "Sunday",
    time: "12:30 PM",
    description:
      "Our Creative Arts Ministry is dedicated to creating a vibrant space where these gifts can flourish, and where we can collectively use them to glorify the Lord.",
    imageUrl: "/ministry-creative.jpg",
    location: "Jo Richardson - Drama Studio 2",
    leaders: [{ name: "Nathan Gordon" }],
    aboutSections: [
      {
        body: [
          "At Pag-Asa Centre, we believe that every individual is uniquely gifted by God with an array of talents and abilities. Our Creative Arts Ministry is dedicated to creating a vibrant space where these gifts can flourish, and where we can collectively use them to glorify the Lord.",
        ],
      },
      {
        heading:
          "Discover Your Creative Calling at Pagasa Centre: Creative Arts Ministry",
        body: [
          "\"God has given each of you a gift from his great variety of spiritual gifts. Use them well to serve one another.\" — 1 Peter 4:10 (NLT)",
        ],
      },
      {
        heading: "The Power of Creative Expression",
        body: [
          "Our Creative Arts Ministry is all about the beautiful fusion of faith and artistic expression. We find inspiration in the words of 1 Peter 4:10, which remind us that our spiritual gifts are meant to be shared to serve one another and bring glory to God. Through the captivating mediums of dance and acting, we aim to spread joy, love, and our heartfelt praise through the powerful language of movement.",
        ],
      },
      {
        heading: "Meet Our Visionary Leader",
        body: [
          "Under the expert guidance of our visionary leader, Nathan Gordon, a seasoned professional dancer and choreographer, our ministry gathers weekly to craft and refine church-wide productions that inspire, uplift, and engage. Nathan's passion for the arts and unwavering faith in God's grace infuse our ministry with boundless creativity and enthusiasm.",
        ],
      },
      {
        heading: "Open Doors, Open Hearts",
        body: [
          "Whether you have been blessed with a creative gift that's ready to shine or if you're simply intrigued and eager to explore your artistic side, the doors of our Creative Arts Ministry are wide open to all. We believe that creativity knows no bounds, and everyone is welcome to join us on this journey of discovery, expression, and faith.",
        ],
      },
      {
        heading: "Join Us Today",
        body: [
          "Come and be a part of a community where your creativity is celebrated, and your artistic journey is nurtured. At Pag-Asa Centre's Creative Arts Ministry, we are more than a team; we are a family united by our love for God and our passion for creativity. Together, we seek to create meaningful, impactful, and spiritually uplifting productions that touch hearts and inspire souls.",
        ],
      },
      {
        heading: "Discover, Create, Worship",
        body: [
          "Unlock the door to your creative potential, and let your talents shine as a vibrant part of our Creative Arts Ministry. Together, we will illuminate the world with the message of God's love and grace through the universal language of art and expression.",
          "Join us and let your creative spirit soar at Pag-Asa Centre's Creative Arts Ministry by clicking \"Get Involved\" and filling in the form.",
        ],
      },
      {
        heading: "Ministry activities and schedule",
        body: [
          "Day: Sundays",
          "Time: 12:30 — 13:30",
          "Location: Jo Richardson — Drama Studio 2",
        ],
      },
    ],
  },
  {
    id: "music-ministry",
    getInvolvedHref: "/ministry/music-ministry/get-involved",
    name: "Music Ministry",
    day: "Saturday",
    time: "9:00 AM",
    description:
      "Through music, we have the privilege to lead ourselves and others into a profound connection with the Divine. Our songs and melodies become a conduit through which we offer ourselves as living sacrifices wholly dedicated to the Lord's purpose.",
    imageUrl: "/ministry-music.jpg",
    location: "77 Oval Road North, RM10 9ET",
    leaders: [{ name: "Rommel Butawan" }],
    aboutSections: [
      {
        body: [
          "\"In the music ministry, we are called to offer our bodies as a living sacrifice, holy and pleasing to God (Romans 12:1). This act of consecration resonates deeply with the essence of worship described in Scripture: 'When the true worshipers will worship the Father in spirit and truth, for the Father is seeking such people to worship Him. God is spirit, and those who worship Him must worship in spirit and truth.' (John 4:22-24)",
          "As musicians and worshipers, our role is to create an environment where the and truth of God are palpable. Through music, we have the privilege to lead ourselves and others into a profound connection with the Divine. Our songs and melodies become a conduit through which we offer ourselves as living sacrifices wholly dedicated to the Lord's purpose.",
          "In this ministry, we understand that genuine worship goes beyond external performances; it delves into the depths of our spirits and aligns our hearts with the truth of God's Word. We are not just singers and instrumentalists; we are worshipers who seek to honour God by worshiping Him in spirit and truth, offering our very selves as pleasing offerings to the Father. As we engage in this true and proper worship, we answer the divine call to seek and serve Him with all our hearts, all our souls, and all our musical talents.\"",
        ],
      },
      {
        heading: "How to get involved in the ministry?",
        body: [
          "Getting involved in a ministry can be a fulfilling way to use your gifts and talents for a higher purpose. It's an opportunity to contribute to your faith community and deepen your own spiritual growth while serving others.",
        ],
        subsections: [
          {
            heading: "Identify Your Gifts and Talents",
            body: [
              "Recognise your unique gifts and talents, such as singing, playing an instrument, song-writing, or sound engineering. Consider what you are passionate about and where you feel most skilled.",
            ],
          },
          {
            heading: "Prayer and Reflection",
            body: [
              "Spend time in prayer and reflection to discern if a specific ministry, like a music ministry, aligns with your calling and spiritual journey. Seek guidance from mentors, pastors, or spiritual advisors.",
            ],
          },
          {
            heading: "Join a Cell Group",
            body: [
              "We are a Cell Church. Cell groups or small groups are organized for fellowship, Bible study, evangelism and mutual support. Inquire about joining a cell group that focuses on spiritual growth and fruitfulness.",
            ],
          },
          {
            heading: "Connect with Leaders",
            body: [
              "Reach out to the leaders of the music ministry or the relevant ministry you're interested in. Express your interest and inquire about opportunities to serve. They can provide insights into current needs and expectations.",
            ],
          },
          {
            heading: "Training and Development",
            body: [
              "If necessary, invest in training or honing your skills. Take music lessons, practice regularly, or attend workshops to improve your musical abilities. Ministry often requires a commitment to excellence.",
            ],
          },
          {
            heading: "Volunteer",
            body: [
              "We strongly believe in the power of volunteerism. Offer to volunteer your time and talents. Start small, perhaps by joining the choir or assisting with music-related tasks. Serving in a supportive role like setting up and pack up can help you become familiar with the ministry and its members.",
            ],
          },
          {
            heading: "Build Relationships",
            body: [
              "Forge relationships with fellow ministry members and leaders. Establishing connections within the ministry can help you integrate and find your place within the team.",
            ],
          },
          {
            heading: "Serve with Humility",
            body: [
              "Remember that ministry is about serving others and God, not seeking personal recognition or glory. Approach your service with humility and a servant's heart.",
            ],
          },
        ],
      },
      {
        heading: "Ministry activities and schedule",
        body: [
          "Worship practices/rehearsals every 9am Saturday at 77 Oval Road North RM10 9ET in the Summer House.",
        ],
      },
    ],
  },
  {
    id: "ushering-security",
    getInvolvedHref: "/ministry/ushering-security/get-involved",
    name: "Ushering & Security",
    day: "Sunday",
    time: "2:00 PM",
    description:
      "Ushers are the first representatives of Jesus Christ that people meet at a worship service.",
    imageUrl: "/ministry-ushering.jpg",
    leaders: [{ name: "Bhing Oliveros" }, { name: "Ash Ramanah" }],
  },
];

export const featuredMinistryIds = [
  "sunday-celebration",
  "production-team",
  "childrens-ministry",
  "media-ministry",
  "wildsons",
] as const;

export const featuredMinistries: Ministry[] = featuredMinistryIds
  .map((id) => ministries.find((m) => m.id === id))
  .filter((m): m is Ministry => Boolean(m));

export function getMinistryById(id: string): Ministry | undefined {
  return ministries.find((m) => m.id === id);
}
