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
 * What a person approves when they schedule or send a broadcast (ADR 0132, ADR 0272): who wrote it since it was last scheduled or sent, who last changed its segment, how many recipients it would take and every reason Schedule would refuse it now. It is answered for any broadcast that can be read, ready or not, and sends nothing.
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("authors", (n) -> { this.setAuthors(n.getCollectionOfObjectValues(Author::createFromDiscriminatorValue)); });
        deserializerMap.put("hosts", (n) -> { this.setHosts(n.getCollectionOfObjectValues(ReviewHost::createFromDiscriminatorValue)); });
        deserializerMap.put("recipients", (n) -> { this.setRecipients(n.getIntegerValue()); });
        deserializerMap.put("refusals", (n) -> { this.setRefusals(n.getCollectionOfObjectValues(ReviewRefusal::createFromDiscriminatorValue)); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("segmentAuthor", (n) -> { this.setSegmentAuthor(n.getObjectValue(Author::createFromDiscriminatorValue)); });
        deserializerMap.put("segmentVersion", (n) -> { this.setSegmentVersion(n.getIntegerValue()); });
        deserializerMap.put("warnings", (n) -> { this.setWarnings(n.getCollectionOfObjectValues(ReviewWarning::createFromDiscriminatorValue)); });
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
     * Gets the recipients property value. The recipients the broadcast would take now, the count Schedule answers (ADR 0149): absent while no audience is chosen or the audience cannot be counted
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRecipients() {
        return this.backingStore.get("recipients");
    }
    /**
     * Gets the refusals property value. Every reason Schedule and Send would refuse the broadcast now, each with the code Schedule refuses with; empty for a broadcast that is ready
     * @return a {@link java.util.List<ReviewRefusal>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ReviewRefusal> getRefusals() {
        return this.backingStore.get("refusals");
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
     * Gets the segmentVersion property value. The version of the segment `recipients` was counted on, the one Schedule would pin (ADR 0316): absent while no segment is chosen
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSegmentVersion() {
        return this.backingStore.get("segmentVersion");
    }
    /**
     * Gets the warnings property value. Everything the broadcast would go out with that deserves a look and blocks nothing (ADR 0272): the content checks of an email, the send cap, a jump in the sending domain&apos;s volume. Empty for a broadcast with none, and always for a channel other than email beyond the send cap
     * @return a {@link java.util.List<ReviewWarning>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ReviewWarning> getWarnings() {
        return this.backingStore.get("warnings");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("authors", this.getAuthors());
        writer.writeCollectionOfObjectValues("hosts", this.getHosts());
        writer.writeIntegerValue("recipients", this.getRecipients());
        writer.writeCollectionOfObjectValues("refusals", this.getRefusals());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeObjectValue("segmentAuthor", this.getSegmentAuthor());
        writer.writeIntegerValue("segmentVersion", this.getSegmentVersion());
        writer.writeCollectionOfObjectValues("warnings", this.getWarnings());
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
     * Sets the recipients property value. The recipients the broadcast would take now, the count Schedule answers (ADR 0149): absent while no audience is chosen or the audience cannot be counted
     * @param value Value to set for the recipients property.
     */
    public void setRecipients(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("recipients", value);
    }
    /**
     * Sets the refusals property value. Every reason Schedule and Send would refuse the broadcast now, each with the code Schedule refuses with; empty for a broadcast that is ready
     * @param value Value to set for the refusals property.
     */
    public void setRefusals(@jakarta.annotation.Nullable final java.util.List<ReviewRefusal> value) {
        this.backingStore.set("refusals", value);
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
    /**
     * Sets the segmentVersion property value. The version of the segment `recipients` was counted on, the one Schedule would pin (ADR 0316): absent while no segment is chosen
     * @param value Value to set for the segmentVersion property.
     */
    public void setSegmentVersion(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("segmentVersion", value);
    }
    /**
     * Sets the warnings property value. Everything the broadcast would go out with that deserves a look and blocks nothing (ADR 0272): the content checks of an email, the send cap, a jump in the sending domain&apos;s volume. Empty for a broadcast with none, and always for a channel other than email beyond the send cap
     * @param value Value to set for the warnings property.
     */
    public void setWarnings(@jakarta.annotation.Nullable final java.util.List<ReviewWarning> value) {
        this.backingStore.set("warnings", value);
    }
}
