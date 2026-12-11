package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * What a person approves when they schedule or send a broadcast (ADR 0132): who wrote it since it was last scheduled or sent, and who last changed its segment. It refuses what Schedule and Send would refuse for the audience and the From: a draft whose audience is not chosen, or an email broadcast whose From is on no verified sending domain, has none.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BroadcastReview implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BroadcastReview} and sets the default values.
     */
    public BroadcastReview() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BroadcastReview}
     */
    @jakarta.annotation.Nonnull
    public static BroadcastReview createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new BroadcastReview();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the authors property value. Every author of a change to the broadcast since it was last scheduled or sent, earliest first
     * @return a {@link java.util.List<Author>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<Author> getAuthors() {
        return this.backingStore.get("authors");
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("authors", (n) -> { this.setAuthors(n.getCollectionOfObjectValues(Author::createFromDiscriminatorValue)); });
        deserializerMap.put("hosts", (n) -> { this.setHosts(n.getCollectionOfObjectValues(ReviewHost::createFromDiscriminatorValue)); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("segmentAuthor", (n) -> { this.setSegmentAuthor(n.getObjectValue(Author::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the hosts property value. Every host the broadcast&apos;s links and images reach, each once and by name, then the links whose host is decided per recipient
     * @return a {@link java.util.List<ReviewHost>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ReviewHost> getHosts() {
        return this.backingStore.get("hosts");
    }
    /**
     * Gets the revision property value. The broadcast&apos;s revision the review was computed on (ADR 0119): Schedule and Send name the revision they approve
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
    }
    /**
     * Gets the segmentAuthor property value. Who last changed the segment the broadcast is sent to: its author with the latest write. Absent while no segment is chosen or when nobody wrote the segment
     * @return a {@link Author}
     */
    @jakarta.annotation.Nullable
    public Author getSegmentAuthor() {
        return this.backingStore.get("segmentAuthor");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("authors", this.getAuthors());
        writer.writeCollectionOfObjectValues("hosts", this.getHosts());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeObjectValue("segmentAuthor", this.getSegmentAuthor());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the authors property value. Every author of a change to the broadcast since it was last scheduled or sent, earliest first
     * @param value Value to set for the authors property.
     */
    public void setAuthors(@jakarta.annotation.Nullable final java.util.List<Author> value) {
        this.backingStore.set("authors", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the hosts property value. Every host the broadcast&apos;s links and images reach, each once and by name, then the links whose host is decided per recipient
     * @param value Value to set for the hosts property.
     */
    public void setHosts(@jakarta.annotation.Nullable final java.util.List<ReviewHost> value) {
        this.backingStore.set("hosts", value);
    }
    /**
     * Sets the revision property value. The broadcast&apos;s revision the review was computed on (ADR 0119): Schedule and Send name the revision they approve
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the segmentAuthor property value. Who last changed the segment the broadcast is sent to: its author with the latest write. Absent while no segment is chosen or when nobody wrote the segment
     * @param value Value to set for the segmentAuthor property.
     */
    public void setSegmentAuthor(@jakarta.annotation.Nullable final Author value) {
        this.backingStore.set("segmentAuthor", value);
    }
}
