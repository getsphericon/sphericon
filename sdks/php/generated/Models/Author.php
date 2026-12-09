<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Who wrote a change to an authored object (ADR 0132)
*/
class Author implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new Author and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return Author
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): Author {
        return new Author();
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
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the client property value. The client of an Agent connection; absent for any other kind
     * @return AuthorClient|null
    */
    public function getClient(): ?AuthorClient {
        $val = $this->getBackingStore()->get('client');
        if (is_null($val) || $val instanceof AuthorClient) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'client'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'client' => fn(ParseNode $n) => $o->setClient($n->getObjectValue([AuthorClient::class, 'createFromDiscriminatorValue'])),
            'firstWriteAt' => fn(ParseNode $n) => $o->setFirstWriteAt($n->getDateTimeValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(AuthorKind::class)),
            'lastWriteAt' => fn(ParseNode $n) => $o->setLastWriteAt($n->getDateTimeValue()),
            'token' => fn(ParseNode $n) => $o->setToken($n->getObjectValue([AuthorToken::class, 'createFromDiscriminatorValue'])),
            'user' => fn(ParseNode $n) => $o->setUser($n->getObjectValue([AuthorUser::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the firstWriteAt property value. The author's first write since the object was last approved, or since it was made for an object never approved (a segment, a template)
     * @return DateTime|null
    */
    public function getFirstWriteAt(): ?DateTime {
        $val = $this->getBackingStore()->get('firstWriteAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'firstWriteAt'");
    }

    /**
     * Gets the kind property value. What wrote it
     * @return AuthorKind|null
    */
    public function getKind(): ?AuthorKind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof AuthorKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the lastWriteAt property value. The author's last write
     * @return DateTime|null
    */
    public function getLastWriteAt(): ?DateTime {
        $val = $this->getBackingStore()->get('lastWriteAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lastWriteAt'");
    }

    /**
     * Gets the token property value. The token: absent for a User in the app
     * @return AuthorToken|null
    */
    public function getToken(): ?AuthorToken {
        $val = $this->getBackingStore()->get('token');
        if (is_null($val) || $val instanceof AuthorToken) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'token'");
    }

    /**
     * Gets the user property value. The User: a User in the app, the User of a Personal token or of an Agent connection; absent for the Workspace's API token
     * @return AuthorUser|null
    */
    public function getUser(): ?AuthorUser {
        $val = $this->getBackingStore()->get('user');
        if (is_null($val) || $val instanceof AuthorUser) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'user'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('client', $this->getClient());
        $writer->writeDateTimeValue('firstWriteAt', $this->getFirstWriteAt());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeDateTimeValue('lastWriteAt', $this->getLastWriteAt());
        $writer->writeObjectValue('token', $this->getToken());
        $writer->writeObjectValue('user', $this->getUser());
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
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the client property value. The client of an Agent connection; absent for any other kind
     * @param AuthorClient|null $value Value to set for the client property.
    */
    public function setClient(?AuthorClient $value): void {
        $this->getBackingStore()->set('client', $value);
    }

    /**
     * Sets the firstWriteAt property value. The author's first write since the object was last approved, or since it was made for an object never approved (a segment, a template)
     * @param DateTime|null $value Value to set for the firstWriteAt property.
    */
    public function setFirstWriteAt(?DateTime $value): void {
        $this->getBackingStore()->set('firstWriteAt', $value);
    }

    /**
     * Sets the kind property value. What wrote it
     * @param AuthorKind|null $value Value to set for the kind property.
    */
    public function setKind(?AuthorKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the lastWriteAt property value. The author's last write
     * @param DateTime|null $value Value to set for the lastWriteAt property.
    */
    public function setLastWriteAt(?DateTime $value): void {
        $this->getBackingStore()->set('lastWriteAt', $value);
    }

    /**
     * Sets the token property value. The token: absent for a User in the app
     * @param AuthorToken|null $value Value to set for the token property.
    */
    public function setToken(?AuthorToken $value): void {
        $this->getBackingStore()->set('token', $value);
    }

    /**
     * Sets the user property value. The User: a User in the app, the User of a Personal token or of an Agent connection; absent for the Workspace's API token
     * @param AuthorUser|null $value Value to set for the user property.
    */
    public function setUser(?AuthorUser $value): void {
        $this->getBackingStore()->set('user', $value);
    }

}
