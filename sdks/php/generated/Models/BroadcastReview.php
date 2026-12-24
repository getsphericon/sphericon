<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * What a person approves when they schedule or send a broadcast (ADR 0132, ADR 0272): who wrote it since it was last scheduled or sent, who last changed its segment, how many recipients it would take and every reason Schedule would refuse it now. It is answered for any broadcast that can be read, ready or not, and sends nothing.
*/
class BroadcastReview implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BroadcastReview and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BroadcastReview
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BroadcastReview {
        return new BroadcastReview();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the authors property value. Every author of a change to the broadcast since it was last scheduled or sent, earliest first
     * @return array<Author>|null
    */
    public function getAuthors(): ?array {
        $val = $this->getBackingStore()->get('authors');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, Author::class);
            /** @var array<Author>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'authors'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'authors' => fn(ParseNode $n) => $o->setAuthors($n->getCollectionOfObjectValues([Author::class, 'createFromDiscriminatorValue'])),
            'hosts' => fn(ParseNode $n) => $o->setHosts($n->getCollectionOfObjectValues([ReviewHost::class, 'createFromDiscriminatorValue'])),
            'recipients' => fn(ParseNode $n) => $o->setRecipients($n->getIntegerValue()),
            'refusals' => fn(ParseNode $n) => $o->setRefusals($n->getCollectionOfObjectValues([ReviewRefusal::class, 'createFromDiscriminatorValue'])),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'segmentAuthor' => fn(ParseNode $n) => $o->setSegmentAuthor($n->getObjectValue([Author::class, 'createFromDiscriminatorValue'])),
            'segmentVersion' => fn(ParseNode $n) => $o->setSegmentVersion($n->getIntegerValue()),
            'warnings' => fn(ParseNode $n) => $o->setWarnings($n->getCollectionOfObjectValues([ReviewWarning::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the hosts property value. Every host the broadcast's links and images reach, each once and by name, then the links whose host is decided per recipient
     * @return array<ReviewHost>|null
    */
    public function getHosts(): ?array {
        $val = $this->getBackingStore()->get('hosts');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ReviewHost::class);
            /** @var array<ReviewHost>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'hosts'");
    }

    /**
     * Gets the recipients property value. The recipients the broadcast would take now, the count Schedule answers (ADR 0149): absent while no audience is chosen or the audience cannot be counted
     * @return int|null
    */
    public function getRecipients(): ?int {
        $val = $this->getBackingStore()->get('recipients');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recipients'");
    }

    /**
     * Gets the refusals property value. Every reason Schedule and Send would refuse the broadcast now, each with the code Schedule refuses with; empty for a broadcast that is ready
     * @return array<ReviewRefusal>|null
    */
    public function getRefusals(): ?array {
        $val = $this->getBackingStore()->get('refusals');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ReviewRefusal::class);
            /** @var array<ReviewRefusal>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'refusals'");
    }

    /**
     * Gets the revision property value. The broadcast's revision the review was computed on (ADR 0119): Schedule and Send name the revision they approve
     * @return int|null
    */
    public function getRevision(): ?int {
        $val = $this->getBackingStore()->get('revision');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revision'");
    }

    /**
     * Gets the segmentAuthor property value. Who last changed the segment the broadcast is sent to: its author with the latest write. Absent while no segment is chosen or when nobody wrote the segment
     * @return Author|null
    */
    public function getSegmentAuthor(): ?Author {
        $val = $this->getBackingStore()->get('segmentAuthor');
        if (is_null($val) || $val instanceof Author) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'segmentAuthor'");
    }

    /**
     * Gets the segmentVersion property value. The version of the segment `recipients` was counted on, the one Schedule would pin (ADR 0316): absent while no segment is chosen
     * @return int|null
    */
    public function getSegmentVersion(): ?int {
        $val = $this->getBackingStore()->get('segmentVersion');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'segmentVersion'");
    }

    /**
     * Gets the warnings property value. Everything the broadcast would go out with that deserves a look and blocks nothing (ADR 0272): the content checks of an email, the send cap, a jump in the sending domain's volume. Empty for a broadcast with none, and always for a channel other than email beyond the send cap
     * @return array<ReviewWarning>|null
    */
    public function getWarnings(): ?array {
        $val = $this->getBackingStore()->get('warnings');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ReviewWarning::class);
            /** @var array<ReviewWarning>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'warnings'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('authors', $this->getAuthors());
        $writer->writeCollectionOfObjectValues('hosts', $this->getHosts());
        $writer->writeIntegerValue('recipients', $this->getRecipients());
        $writer->writeCollectionOfObjectValues('refusals', $this->getRefusals());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeObjectValue('segmentAuthor', $this->getSegmentAuthor());
        $writer->writeIntegerValue('segmentVersion', $this->getSegmentVersion());
        $writer->writeCollectionOfObjectValues('warnings', $this->getWarnings());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the authors property value. Every author of a change to the broadcast since it was last scheduled or sent, earliest first
     * @param array<Author>|null $value Value to set for the authors property.
    */
    public function setAuthors(?array $value): void {
        $this->getBackingStore()->set('authors', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the hosts property value. Every host the broadcast's links and images reach, each once and by name, then the links whose host is decided per recipient
     * @param array<ReviewHost>|null $value Value to set for the hosts property.
    */
    public function setHosts(?array $value): void {
        $this->getBackingStore()->set('hosts', $value);
    }

    /**
     * Sets the recipients property value. The recipients the broadcast would take now, the count Schedule answers (ADR 0149): absent while no audience is chosen or the audience cannot be counted
     * @param int|null $value Value to set for the recipients property.
    */
    public function setRecipients(?int $value): void {
        $this->getBackingStore()->set('recipients', $value);
    }

    /**
     * Sets the refusals property value. Every reason Schedule and Send would refuse the broadcast now, each with the code Schedule refuses with; empty for a broadcast that is ready
     * @param array<ReviewRefusal>|null $value Value to set for the refusals property.
    */
    public function setRefusals(?array $value): void {
        $this->getBackingStore()->set('refusals', $value);
    }

    /**
     * Sets the revision property value. The broadcast's revision the review was computed on (ADR 0119): Schedule and Send name the revision they approve
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the segmentAuthor property value. Who last changed the segment the broadcast is sent to: its author with the latest write. Absent while no segment is chosen or when nobody wrote the segment
     * @param Author|null $value Value to set for the segmentAuthor property.
    */
    public function setSegmentAuthor(?Author $value): void {
        $this->getBackingStore()->set('segmentAuthor', $value);
    }

    /**
     * Sets the segmentVersion property value. The version of the segment `recipients` was counted on, the one Schedule would pin (ADR 0316): absent while no segment is chosen
     * @param int|null $value Value to set for the segmentVersion property.
    */
    public function setSegmentVersion(?int $value): void {
        $this->getBackingStore()->set('segmentVersion', $value);
    }

    /**
     * Sets the warnings property value. Everything the broadcast would go out with that deserves a look and blocks nothing (ADR 0272): the content checks of an email, the send cap, a jump in the sending domain's volume. Empty for a broadcast with none, and always for a channel other than email beyond the send cap
     * @param array<ReviewWarning>|null $value Value to set for the warnings property.
    */
    public function setWarnings(?array $value): void {
        $this->getBackingStore()->set('warnings', $value);
    }

}
